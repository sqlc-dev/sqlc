# Contributing to sqlc

Thanks for your interest in improving sqlc! This guide covers how to propose a
change and what a pull request needs before it can be merged. For building
sqlc and running its tests in detail, see the
[development guide](https://docs.sqlc.dev/en/latest/guides/development.html).

## Questions and bug reports

- Ask questions and discuss ideas on [Discord](https://discord.gg/EcXzGe5SEs).
- Report bugs and request features through the
  [issue templates](https://github.com/sqlc-dev/sqlc/issues/new/choose).
  A bug report is most useful with a minimal schema, query and `sqlc.yaml`
  that reproduce the problem, ideally as a link to the
  [playground](https://play.sqlc.dev).
- Search existing issues first; many problems have already been reported or
  fixed in a newer release.

## Before you start on a change

For anything beyond a small, obvious fix (a typo, a one-line bug fix with a
test), **open an issue first, or comment on the existing issue**, describing
what you plan to do. This lets a maintainer confirm the change is wanted and
agree on an approach before you spend time on it. Pull requests that arrive
without that discussion, or that have gone stale with merge conflicts, may be
closed.

Support for a new language lives in a separate plugin rather than in this
repository. See the [plugin guide](https://docs.sqlc.dev/en/latest/guides/plugins.html).

## Making a change

1. Fork the repository and create a branch from `main`.
2. Install Go (the version in [`go.mod`](../go.mod)) and build a development
   copy of sqlc:

   ```sh
   go build -o ~/go/bin/sqlc-dev ./cmd/sqlc
   go build -o ~/go/bin/sqlc-gen-json ./cmd/sqlc-gen-json
   ```

3. Make your change and add a test for it (see below).
4. Run the tests and `go vet ./...`.
5. Open a pull request against `main` that links the issue it addresses.

## Tests

**Every behavior change needs an end-to-end test.** sqlc is tested by running
it the way a user does: a schema, a query file, a config, and the committed
output that sqlc is expected to generate. Add a directory under
[`internal/endtoend/testdata/`](../internal/endtoend/testdata) rather than a
`*_test.go` file next to the code. A unit test alone is not enough; use one
only when the behavior cannot be reached through the CLI, and say why in the
test.

- Copy a nearby case for the same engine as a starting point. Each case has a
  `sqlc.json` (or `sqlc.yaml`), `schema.sql`, `query.sql` and the generated
  output.
- Regenerate a case's expected output by running `sqlc-dev generate` in its
  directory and committing the result.
- A case that should fail commits the expected error as `stderr.txt`.
- Iterate on a single case with:

  ```sh
  go test ./internal/endtoend -run 'TestReplay/base/<case>'
  ```

Run the unit tests with `go test ./...`. The full suite also needs running
PostgreSQL and MySQL databases:

```sh
docker compose up -d
go test --tags=examples -timeout 20m ./...
```

Without Docker, `go run ./cmd/sqlc-test-setup install` followed by
`go run ./cmd/sqlc-test-setup start` installs and starts the databases
directly.

## Pull requests

- Keep each pull request focused on one change.
- Describe what changed and why, and link the issue.
- CI runs on every pull request. **For first-time contributors, CI waits for
  a maintainer to approve the run**, so a delay before checks start is
  expected.
- Keep your branch up to date with `main` and resolve merge conflicts while
  the pull request is under review.

## License

By contributing, you agree that your contributions will be licensed under the
[MIT License](../LICENSE) that covers this project.
