# AUMC Tools - Development Guide

`aumc` is written in Go. The Python version in `aumc/` is kept for comparison and is no longer developed.

## Commands
```bash
make build                                    # Build bin/aumc for this computer
make test                                     # Run the unit tests
golangci-lint run                             # Lint, as CI does
./docker-test.sh                              # Create and delete a real world in Docker
```

## Code Layout
- `cmd/`: command-line commands (Cobra). They parse flags and call `internal/minecraft`.
- `internal/minecraft/`: the work itself, by running `msm`, `git` and `java`
- `internal/config/`: configuration file and built-in defaults
- `internal/mcprops/`: `server.properties` files

## Conventions
- Return errors with context (`fmt.Errorf("...: %w", err)`) so that commands exit non-zero
- Run external commands through `AuMc.run`, which tests replace with a fake
- MSM often exits 0 when it fails, so check the result on disk before relying on it
- Check names and paths from users or the config before using them to delete anything

## Development Workflow

For each new work task session:


1. Read the MIGRATION_PLAN.md file to make sure it is understood.
2. Review the task(s) in the step we'll be working on.
3. Create a new git branch and check it out.
4. Push the empty branch to origin.
5. Create a draft pull request against the new branch.
6. Start work.

Once work is complete and the branch has been successfully merged to main:

1. Checkout main
2. Pull all changes.
3. Delete the local work branch