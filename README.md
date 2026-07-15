# GopherCon GitHub Copilot Exercises

Six Go exercises for trying GitHub Copilot. The first five are short, focused
tasks. Scenario 6 is a more substantial exercise designed for Agent mode.

## Start in a Codespace

1. Open this repository on GitHub.
2. Select **Code**, then **Codespaces**, then **Create codespace on booth**.
3. Wait for the terminal to report that the initial `go test ./...` completed.
4. Open [exercises.md](exercises.md) and choose a scenario.

The Codespace includes Go, the Go extension, and the GitHub Copilot extensions.
GitHub Copilot access must be enabled for your GitHub account.

## Run the starters

From the repository root:

```sh
go run ./scenario-01
go test ./scenario-02
go run ./scenario-03
go run ./scenario-04
go run ./scenario-05
go run ./scenario-06
```

Scenario 2 intentionally has no tests yet. `go test` compiles the package until
you ask Copilot to generate its test file.

### Clean one scenario

To discard tracked changes in one scenario and retry that exercise:

```sh
git restore scenario-01
```

`git restore` does not remove untracked files Copilot generates. For example,
after Scenario 2, `scenario-02/stringutil_test.go` remains unless you remove it.

Then remove untracked files from that same scenario:

```sh
git clean -fd -- scenario-01
```

Replace `scenario-01` with the scenario you want to reset. The cleanup command
permanently removes untracked files in that scenario only.

### Clean the whole repository

To restore every tracked file and permanently remove all untracked files across
the repository, run:

```sh
./cleanup.sh
```

The script asks for confirmation before making changes. Use the single-scenario
commands above when you want to preserve work in other exercises.

## Repository layout

Each scenario lives in its own directory so its package can be built and run
independently. The root `go.mod` lets all six scenarios share one workspace
without requiring external dependencies.
