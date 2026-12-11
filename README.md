# sinker

A small Go service that turns plain HTTP requests into Discord webhook messages.

## Requirements

- Go 1.27+ (the version in `go.mod`)
- A [Discord webhook URL](https://support.discord.com/hc/en-us/articles/228383668-Intro-to-Webhooks)

A dev container (`.devcontainer/`) gives you a ready-made Go environment in VS Code or Codespaces.

## Getting started

```sh
git clone https://github.com/Struck713/sinker
cd sinker
go run ./cmd/web
```

The server listens on **`:1323`** and creates `notifications.db` in the working directory on first run.