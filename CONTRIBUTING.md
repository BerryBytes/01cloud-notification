# Contributing to 01cloud Notification Service

Thanks for your interest in contributing.

## Reporting bugs

Please open an issue and include:

- A clear summary and expected behavior
- Steps to reproduce
- Actual behavior and logs/error messages
- Environment details (OS, Go version, backend type)

Use the Bug Report issue template when available.

## Suggesting features

Open a feature request issue with:

- Problem statement
- Proposed solution
- Alternatives considered
- Potential breaking changes

## Development setup

1. Fork and clone the repository.
2. Install prerequisites:
   - Go 1.22+
   - `protoc` (if regenerating protobuf files)
   - `pre-commit` (recommended)
3. Prepare environment:
   - Copy `.env.sample` to `.env`
   - Configure required variables for your selected store/message backend
4. Install hooks:

   ```bash
   pre-commit install
   ```

5. Run locally:

   ```bash
   go mod download
   pre-commit run --all-files
   go test ./...
   go run .
   ```

## Branch naming conventions

Use one of the following branch prefixes:

- `feat/<short-description>`
- `fix/<short-description>`
- `docs/<short-description>`
- `refactor/<short-description>`
- `test/<short-description>`
- `chore/<short-description>`

## Pull request process

1. Keep PRs focused and small.
2. Link related issue(s) in the PR description (for example, `Closes #123`).
3. Ensure checks pass (lint/tests/pre-commit).
4. Update docs and changelog when behavior changes.
5. Request review from maintainers.
6. If your change affects Docker or deployment behavior, run the Trivy hook locally.

## Coding standards

- Follow idiomatic Go (`gofmt`, `go vet`).
- Prefer clear, small functions and explicit error handling.
- Add or update tests for behavior changes.
- Avoid hardcoded secrets, credentials, or environment-specific URLs.
- Keep public API changes backward-compatible when possible.

## Commit style

Use Conventional Commit style when possible:

- `feat: add mark-all filter`
- `fix(store): handle nil message`
- `docs: update configuration guide`
