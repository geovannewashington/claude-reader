# Claude Reader

Read Claude Code replies in the browser, with your own theme and font.

## Run

```sh
docker compose up -d --build
```

Open http://127.0.0.1:42069.

## Connect Claude Code

Add this to the `settings.json` of your Claude Code config folder
(`~/.claude`, or the folder in `CLAUDE_CONFIG_DIR`). Keep any hooks you already have.

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          { "type": "http", "url": "http://127.0.0.1:42069/api/hook", "timeout": 3 }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          { "type": "http", "url": "http://127.0.0.1:42069/api/hook", "timeout": 3 }
        ]
      }
    ]
  }
}
```

## Notes

- Every project that uses that config folder is recorded, including work ones.
- Prompts and replies are saved as plain text in the `data` volume. Delete them in the page,
  or remove everything with `docker compose down -v`.
- There is no login. Any program or user on this machine can read and write through the port.
- Only the final message of each turn is saved. Replies sent while the app is stopped are lost.

## Develop

```sh
go test ./...
go run ./cmd/claude-reader   # system fonts are used outside Docker
```

## Layout

```
cmd/claude-reader/   program entry point
internal/server/     HTTP routes, handlers and protections
internal/store/      sessions and replies, saved as JSON
web/                 page, styles and scripts
scripts/             font download used by the Docker build
```
