#!/bin/bash

# Test script for the AUMC Go application.
# Runs inside the Docker test container. It creates a world with a real
# Minecraft server, then deletes it, so it needs internet access.

set -u

VERSION="${AUMC_TEST_VERSION:-1.20.4}"
JARGROUP="aumc_test_${VERSION//./_}"
WORLD="aumc_docker_test"
MSM_PATH="/opt/msm"
SERVER="$MSM_PATH/servers/$WORLD"
BINARY="/workspace/bin/aumc-linux-amd64"
MANIFEST="https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'
TESTS_PASSED=0
TESTS_FAILED=0

# aumc saves backups in $HOME, so use a temporary one
HOME="$(mktemp -d)"
export HOME
OUTPUT="$HOME/output.txt"

remove_test_world() {
    if [ -d "$SERVER" ]; then
        sudo msm "$WORLD" stop now > /dev/null 2>&1
        sudo rm -rf "$SERVER"
    fi
    sudo rm -rf "$MSM_PATH/archives/"{backups,logs,worlds}"/$WORLD" "/dev/shm/msm/$WORLD"
}
trap 'remove_test_world; rm -rf "$HOME"' EXIT

# run_test <name> <command> [args...]: passes if the command succeeds
run_test() {
    local test_name="$1"
    shift
    echo -n "Testing: $test_name ... "
    if "$@" > "$OUTPUT" 2>&1; then
        echo -e "${GREEN}PASSED${NC}"
        TESTS_PASSED=$((TESTS_PASSED + 1))
    else
        echo -e "${RED}FAILED${NC}"
        sed 's/^/    /' "$OUTPUT"
        TESTS_FAILED=$((TESTS_FAILED + 1))
        return 1
    fi
}

fails() { ! "$@"; }

answer() {
    local reply="$1"
    shift
    echo "$reply" | "$@"
}

summary() {
    echo ""
    echo "========================================="
    echo -e "Tests Passed: ${GREEN}$TESTS_PASSED${NC}"
    echo -e "Tests Failed: ${RED}$TESTS_FAILED${NC}"
    echo "========================================="
    [ "$TESTS_FAILED" -eq 0 ]
    exit
}

init_creates_files() {
    answer y aumc init && [ -s config.json ] && [ -s server.properties.template ]
}

write_config() {
    jq --arg msm "$MSM_PATH" --arg template "$HOME/server.properties.template" \
        '.msm_path = $msm | .world_config.server_properties_template = $template | .op_usernames = ["aumc_test_op"]' \
        config.json > new.json && mv new.json config.json
}

# Creates a jargroup for the official Minecraft server jar
add_jargroup() {
    [ -d "$MSM_PATH/jars/$JARGROUP" ] && return 0
    local package_url jar_url
    package_url="$(curl -fsSL "$MANIFEST" | jq -er --arg v "$VERSION" '.versions[] | select(.id == $v) | .url')" || return 1
    jar_url="$(curl -fsSL "$package_url" | jq -er '.downloads.server.url')" || return 1
    sudo msm jargroup create "$JARGROUP" "$jar_url"
}

server_started() { sudo grep -h 'Done (' "$SERVER/logs/latest.log"; }
server_stopped() { ! pgrep -f "SCREEN.*msm-$WORLD"; }
world_configured() {
    sudo grep -x "motd=Autism Up - $WORLD" "$SERVER/server.properties" &&
        sudo grep -x "eula=true" "$SERVER/eula.txt" &&
        [ "$(stat -c %U "$SERVER/server.properties")" = minecraft ]
}
world_kept() { [ -d "$SERVER" ] && ls "$MSM_PATH/archives/backups/$WORLD/"*.zip; }
world_gone() { [ ! -e "$SERVER" ] && [ ! -e "$MSM_PATH/archives/backups/$WORLD" ]; }
backup_has_world() {
    local newest
    newest="$(ls "$HOME"/*.zip | tail -n 1)"
    unzip -l "$newest" | grep "$WORLD/.*level.dat"
}

echo "========================================="
echo "AUMC Go Application Test Suite"
echo "========================================="
echo ""

if [ ! -f "$BINARY" ]; then
    echo -e "${RED}Error: $BINARY was not found. Run: make build-linux${NC}"
    exit 1
fi
sudo install -m 755 "$BINARY" /usr/local/bin/aumc || exit 1
cd "$HOME" || exit 1
remove_test_world

echo "--- Basic commands"
run_test "aumc runs" aumc --help || summary
run_test "init creates the default files" init_creates_files || summary
run_test "config can be edited" write_config || summary
export AU_CONFIG_FILE="$HOME/config.json"
run_test "check-config" aumc check-config
run_test "reload-config" aumc reload-config
run_test "delete-world needs a name" fails aumc delete-world
run_test "reserved world names are rejected" fails aumc delete-world --name all
run_test "build-new-jar rejects an empty build directory" fails aumc build-new-jar

echo ""
echo "--- World with a real Minecraft $VERSION server (takes a few minutes)"
run_test "add jargroup $JARGROUP" add_jargroup || summary
run_test "create-new-world" aumc create-new-world --name "$WORLD" --jargroup "$JARGROUP" --version "$VERSION"
run_test "the server started" server_started
run_test "the server was stopped again" server_stopped
run_test "the world is configured" world_configured
run_test "creating the same world again fails" fails aumc create-new-world --name "$WORLD" --jargroup "$JARGROUP" --version "$VERSION"
run_test "delete-world fails when answered no" fails answer n aumc delete-world --name "$WORLD"
run_test "the world and its backup are kept" world_kept
sleep 1 # MSM names backups by the second
run_test "delete-world works when answered yes" answer y aumc delete-world --name "$WORLD"
run_test "the world and its archives are gone" world_gone
run_test "the saved backup contains the world" backup_has_world

summary
