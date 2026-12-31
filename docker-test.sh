#!/bin/bash

# Docker-based test runner for AUMC
# This script builds and runs the test environment using Docker.
#
# Options (environment variables):
#   AUMC_PORT          host port for the Minecraft server (default 25565)
#   AUMC_TEST_VERSION  Minecraft version for the test world (default 1.20.4)

set -e
cd "$(dirname "$0")"

if ! docker compose version > /dev/null 2>&1; then
    echo "Error: Docker Compose v2 ('docker compose') is required."
    echo "The old 'docker-compose' 1.x fails with current versions of Docker."
    echo "See https://docs.docker.com/compose/install/"
    exit 1
fi

echo "========================================="
echo "AUMC Docker Test Environment"
echo "========================================="
echo ""

# Build the Go binary for Linux
echo "Building Linux binary..."
make build-linux
echo ""

# Build the Docker image
echo "Building Docker image..."
docker compose build
echo ""

# Start the container
echo "Starting test container..."
docker compose up -d
echo ""

# Run the test script inside the container
echo "Running tests inside container..."
echo ""
TEST_EXIT_CODE=0
docker compose exec -T -e AUMC_TEST_VERSION minecraft-test bash /workspace/test-aumc.sh || TEST_EXIT_CODE=$?

# Show how to access the container
echo ""
echo "========================================="
echo "Container is running!"
echo "========================================="
echo ""
echo "To access the container shell:"
echo "  docker compose exec minecraft-test bash"
echo ""
echo "To stop the container:"
echo "  docker compose down"
echo ""
echo "To view logs:"
echo "  docker compose logs -f"
echo ""

exit $TEST_EXIT_CODE
