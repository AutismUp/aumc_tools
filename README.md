# Autism Up Minecraft Tool

[![Tests](https://github.com/AutismUp/aumc_tools/actions/workflows/test.yml/badge.svg)](https://github.com/AutismUp/aumc_tools/actions/workflows/test.yml)

## Overview

The Autism Up Minecraft Tool (aumc) is a wrapper script around the various Minecraft utilities needed to
support AU's specific Minecraft configuration. Though not specifically required to support
Minecraft, the tool makes creating, updating and support simpler.

## Installation

`aumc` is a single program with nothing else to install. Run it on the server that has
[MSM (Minecraft Server Manager)](https://github.com/msmhq/msm).

On a Linux server, download the latest release and install it:

```bash
curl -fLO https://github.com/AutismUp/aumc_tools/releases/latest/download/aumc-linux-amd64
sudo install -m 755 aumc-linux-amd64 /usr/local/bin/aumc
aumc --version
```

Builds for macOS and Windows, and a `checksums.txt` file, are on the
[releases page](https://github.com/AutismUp/aumc_tools/releases). To upgrade, repeat the same steps.

## Setup

Create the configuration files in the current directory:

```bash
aumc init
```

This creates two files, and never changes files that already exist:

- `config.json`: the settings for `aumc`. Replace the example world names and operators, and fill in the empty settings.
- `server.properties.template`: the Minecraft settings for new worlds. If you move it, update `server_properties_template` in `config.json`.

Then tell `aumc` where the configuration is, for example in `~/.bashrc`:

```bash
export AU_CONFIG_FILE=/path/to/config.json
```

`--config` overrides `AU_CONFIG_FILE`. If neither is set, `aumc` uses `config.json` in the current
directory, or built-in defaults if there is none. Settings missing from the file also use the defaults.
Run `aumc check-config` to see the settings in effect and which ones still need a value.

## Usage

| Command | What it does |
|---|---|
| `aumc create-new-world --name lobby --jargroup 1_20_4 --version 1.20.4` | Creates a world |
| `aumc create-new-world --from-config` | Creates every world listed in `config.json` |
| `aumc delete-world --name lobby` | Saves a backup to your home directory, then deletes the world after you confirm |
| `aumc delete-world --from-config` | Deletes every world listed in `config.json`, asking about each one |
| `aumc build-new-jar` | Builds the configured Spigot version with BuildTools and copies it to the jar repository |
| `aumc publish-new-jar` | Pushes the configured version's jar to GitHub and creates its MSM jargroup |
| `aumc publish-new-jar --filename spigot-1.21.jar` | Publishes a specific jar from the jar repository |
| `aumc check-config` | Shows the settings in effect |

Run `aumc <command> --help` for details.

## Moving from the Python version

Your existing `config.json` works without changes, as long as `build_directory` and `jar_git_repo` are full paths.

1. Remove the Python version, so that the two don't conflict: `pip uninstall aumc`
2. Install the new version as described above.
3. Run `aumc check-config` to confirm that it reads your settings.

What's different:

- `publish-new-jar` now publishes. In the Python version the command only printed a message.
- `--from_config` is now `--from-config`. The old spelling still works.
- Only `aumc init` offers to create configuration files.
- Commands stop and return an error when a step fails, instead of carrying on.

The Python version is still in the `aumc` directory, but it is no longer developed.

## Building from source

You need [Go](https://go.dev/dl/) 1.23 or later.

```bash
make build      # builds bin/aumc for this computer
make build-all  # builds for Linux, macOS and Windows
make test
```

To publish a release, push a version tag from `main`. GitHub Actions builds and uploads the binaries:

```bash
git tag v1.0.0
git push origin v1.0.0
```

## Test and development setup

For a quick automated test with Docker, see [DOCKER_QUICK_START.md](DOCKER_QUICK_START.md). To test in a virtual
machine that is set up like the live server, follow the steps below.

To test Autism Up Minecraft environment and develop the tool, a development environment should
be created on your local workstation. To setup your workstation to enable this, you'll need a 
few extra pieces of software:

1. [**VirtualBox**](https://www.virtualbox.org/wiki/Downloads) - This is Oracle's open source computer virtualization software. It will allow you to create a virtual minecraft server on your computer.
2. [**Vagrant**](https://www.vagrantup.com/downloads) - Vagrant is an automation tool that will automatically configure the VirtualBox computer the same way the live Minecraft server will be configured.

Download and install these tools before getting started.

After installing VirtualBox and Vagrant, open your command line console, change to a directory where you want to keep your development environment, and run the following commands:

```bash

git clone git@github.com:AutismUp/aumc_tools.git
cd aumc_tools
vagrant up

```

After Vagrant completes the build of the local test server, log on to the server by SSH'ing in using Vagrant:

```bash

vagrant ssh

```

The virtual machine is set up with the Python version of `aumc`. To test the Go version next to it, build it
on your computer with `make build-linux`, then install it under another name inside the virtual machine:

```bash
sudo install -m 755 /vagrant/bin/aumc-linux-amd64 /usr/local/bin/aumc-go
aumc-go --version
```

Finally, in your Minecraft multiplayer serve list add an additional server:

Server Name: AU Test and Development
Serever Address: localhost

You're now ready to test and develop the Autism Up Minecraft experience!!
