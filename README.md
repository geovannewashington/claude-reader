# Claude Reader

Terminals do not fully render Markdown, so long replies are tiring to read. Read
Claude Code replies in the browser instead, with your own theme and font.

![Claude Reader showing a reply about HTTP request flow](docs/screenshot.png)

## Run

```sh
git clone https://github.com/geovannewashington/claude-reader.git
cd claude-reader
docker compose up -d --build
```

Open http://127.0.0.1:42069.

If port 42069 is taken, put `READER_PORT=8080` (or any free port) in a `.env`
file inside the repo, and use that port in the page address and in both hook
URLs below.

You can also read any Markdown: use **Open file**, drop a file on the page, or
paste text with Ctrl+V. It is not saved. Go back with your mouse back button or
Alt+Left. Code blocks have a copy button.

## Connect Claude Code

Add this to the `settings.json` of your Claude Code config folder
(`~/.claude`, or the folder in `CLAUDE_CONFIG_DIR`). Keep any hooks you already have.

```json
{
  "hooks": {
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "curl -sf --noproxy '*' -m 3 -o /dev/null -H 'Content-Type: application/json' --data-binary @- http://127.0.0.1:42069/api/hook || true",
            "timeout": 5
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "curl -sf --noproxy '*' -m 3 -o /dev/null -H 'Content-Type: application/json' --data-binary @- http://127.0.0.1:42069/api/hook || true",
            "timeout": 5
          }
        ]
      }
    ]
  }
}
```

These are `command` hooks on purpose. With the Claude Code sandbox on, `http`
hooks need `127.0.0.1` in `sandbox.network.allowedDomains`, which would also
open it to sandboxed commands.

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

## License

[Apache-2.0](LICENSE). This is an unofficial project, not affiliated with
Anthropic.
