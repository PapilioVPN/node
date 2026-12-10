# Contributing to PapilioVPN Node

This repository is for the main Linux host and installation node. Engine
management belongs in the individual engine node projects.

Search the [issues](https://github.com/PapilioVPN/node/issues) and
[pull requests](https://github.com/PapilioVPN/node/pulls) before opening a change.
For a new operation, describe the caller, the operation's owner, the inputs
and outcomes, the native facilities and the observable checks. Keep changes
small and use clear English for code and commit messages.

Use straightforward Go packages with tests beside their owners. Use native
APIs where they match the operation and verify claimed OS behavior with an
isolated fixture. Keep private configuration, credentials and runtime data out
of contributions. For performance claims, include reproducible workloads and
raw results for equivalent behavior.

Check from the repository root with `GOWORK=off go test -race ./...`,
`GOWORK=off go vet ./...`, and `GOWORK=off go build ./...`. See the
[installer contract](docs/install-xray.md) for the supported behavior. Update
the four README capability tables together when adding a public operation.
