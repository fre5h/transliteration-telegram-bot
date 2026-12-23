# Contributing

Thank you for contributing to **Transliteration Telegram Bot**. This guide covers what you need to get a change merged.

## Contents

- [Ways to contribute](#ways-to-contribute)
- [Development setup](#development-setup)
- [Project layout](#project-layout)
- [Making changes](#making-changes)
- [Commit messages](#commit-messages)
- [Pull requests](#pull-requests)
- [Reporting bugs and requesting features](#reporting-bugs-and-requesting-features)
- [Security](#security)
- [License](#license)

## Ways to contribute

- Report a bug or suggest a feature in [Issues](https://github.com/fre5h/transliteration-telegram-bot/issues).
- Fix a bug or implement an issue someone has already reported.
- Improve tests, documentation or bot replies.

Before you start on a large change, open an issue so we can agree on the approach first.

## Development setup

### Requirements

- [Go](https://go.dev/dl/) 1.27 or newer (CI uses 1.27.5)
- [golangci-lint](https://golangci-lint.run/welcome/install/), latest version
- `make` and `zip`, to build the Lambda archive
- [Docker](https://docs.docker.com/get-docker/), optional, to build the container image

### Get the code

```sh
git clone https://github.com/<your-username>/transliteration-telegram-bot.git
cd transliteration-telegram-bot
go mod download
```

### Common tasks

```sh
go test -race ./...                              # run all tests with the race detector
golangci-lint run                                # lint, the same check CI runs
make aws_lambda                                  # build archive.zip for a linux/arm64 Lambda
docker build -t transliteration-telegram-bot .   # build the container image
```

### Running the bot yourself

The bot reads one environment variable:

| Variable             | Purpose                                             |
|----------------------|-----------------------------------------------------|
| `TELEGRAM_BOT_TOKEN` | Bot token from [@BotFather](https://t.me/BotFather) |

Use a separate test bot for development, never the production one. Do not commit tokens, secrets or `.env` files.

## Project layout

```
cmd/main.go          entry point: Lambda bootstrap and wiring
internal/handler/    Lambda Function URL handler for the Telegram webhook, bot replies and Telegram Bot API client
internal/model/      Telegram API types
internal/mocks/      test doubles for the Telegram and HTTP clients
```

Transliteration itself lives in a separate library, [fre5h/transliteration-go](https://github.com/fre5h/transliteration-go). Bugs in transliteration rules belong there.

## Making changes

1. Fork the repository and create a branch from `main`:
   ```sh
   git checkout -b fix/short-description
   ```
2. Make your change and keep it focused: one fix or feature per pull request.
3. Add or update tests. Every change in behaviour needs a test.
4. Format your code and check that everything passes:
   ```sh
   gofmt -s -w .
   go vet ./...
   golangci-lint run
   go test -race ./...
   ```
5. If you change commands, configuration or build steps, update `README.md`.

### Code style

- Follow [Effective Go](https://go.dev/doc/effective_go) and the [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).
- Keep packages under `internal/`. They are not a public API.
- Return errors with context (`fmt.Errorf("send message: %w", err)`) instead of logging and continuing.
- Avoid new dependencies unless they are clearly needed. Explain why in the pull request.

## Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>: <short summary in the imperative mood>
```

Common types:

| Type       | Use for                                   |
|------------|-------------------------------------------|
| `feat`     | a new feature or command                  |
| `fix`      | a bug fix                                 |
| `test`     | adding or changing tests only             |
| `refactor` | code changes that do not change behaviour |
| `docs`     | documentation only                        |
| `build`    | build, CI, Docker or dependency changes   |
| `chore`    | anything else                             |

Examples:

```
feat: add /help command
fix: reply to non-text messages instead of failing
```

Rebase your branch on `main` before you open a pull request, and squash commits such as `fix tests` or `wip` into meaningful ones.

## Pull requests

Before you open a pull request, check that:

- [ ] the branch is up to date with `main`
- [ ] `go test -race ./...` and `golangci-lint run` pass locally
- [ ] new behaviour has tests
- [ ] `README.md` is updated if needed
- [ ] the description explains **what** changed and **why**, and links the issue (`Closes #123`)

CI runs tests, build, lint and coverage on every pull request. A pull request is merged once CI is green and a maintainer has approved it. Reviews may ask for changes. This is a normal part of the process.

## Reporting bugs and requesting features

When you report a bug, include:

- the text or command you sent to the bot
- what you expected and what happened instead
- the bot version or commit, if you run your own instance

If the transliteration result itself is wrong, check it against the [rules](https://zakon.rada.gov.ua/laws/show/55-2010-%D0%BF#Text) of the Cabinet of Ministers of Ukraine №55 and consider reporting it to [fre5h/transliteration-go](https://github.com/fre5h/transliteration-go/issues) instead.

Do not post personal data, such as real names together with passport or document details, in issues, pull requests or tests.

## Security

Do not report vulnerabilities in public issues. Use [GitHub private vulnerability reporting](https://github.com/fre5h/transliteration-telegram-bot/security/advisories/new) instead.

## License

By contributing, you agree that your contributions are licensed under the [MIT License](../LICENSE) of this project.

Thank you! 💙💛
