# GopherCon GitHub Copilot Exercises

Five short Go exercises for trying GitHub Copilot. Each
exercise starts with runnable code and takes about 3-5 minutes to read and complete.

## Start in a Codespace

1. Open this repository on GitHub.
2. Select **Code**, then **Codespaces**, then **Create codespace on main**.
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
```

Scenario 2 intentionally has no tests yet. `go test` compiles the package until
you ask Copilot to generate its test file.

To discard tracked changes and retry an exercise:

```sh
git restore scenario-01
```

`git restore` does not remove untracked files Copilot generates. For example,
after Scenario 2, `scenario-02/stringutil_test.go` remains unless you remove it.

For a fully clean retry, first preview the untracked files that would be removed:

```sh
git clean -nd -- scenario-02
```

If the preview contains only files you want to delete, remove them:

```sh
git clean -fd -- scenario-02
```

The cleanup command permanently removes untracked files in that scenario only.
Replace `scenario-01` or `scenario-02` with the scenario you want to reset.

## Repository layout

Each scenario lives in its own directory so its package can be built and run
independently. The root `go.mod` lets all five scenarios share one workspace
without requiring external dependencies.