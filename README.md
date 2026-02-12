# mogcli

Microsoft 365 in your terminal.

`mogcli` is a Microsoft Graph CLI for personal and enterprise workflows. It provides a consistent, scriptable interface for Outlook Mail, Calendar, Contacts, Groups, Tasks, and OneDrive.

## Features

- First-class workloads: Outlook Mail, Calendar, Contacts, Groups, Tasks (Microsoft To Do), and OneDrive.
- Profile-based auth for both consumer and enterprise accounts.
- Single active profile model for predictable command behavior.
- Delegated and app-only auth modes (enterprise app-only).
- Stable `--json` and `--plain` output modes for scripting.
- Unstyled plain-text terminal output (no color pipeline).
- Built-in retry/backoff and clear, actionable API error output.

## Install

Homebrew:

```bash
brew install mogcli/tap/mog
```

Prebuilt binaries:

- Download from Releases and place `mog` on your `PATH`.

Build from source:

```bash
git clone https://github.com/<your-org>/mogcli.git
cd mogcli
go build -o bin/mog ./cmd/mog
```

## Quick Start

Register two apps in Microsoft Entra ID:

1. Consumer app registration (MSA audience).
2. Enterprise app registration (work/school audience).

Then login profiles:

Interactive setup (default):

```bash
mog auth
```

Script-friendly login:

```bash
# Consumer (MSA)
mog auth login \
  --profile personal \
  --audience consumer \
  --client-id <consumer-client-id> \
  --scope-workloads mail,calendar,contacts,tasks,onedrive

# Enterprise delegated
mog auth login \
  --profile work \
  --audience enterprise \
  --client-id <enterprise-client-id> \
  --tenant <tenant-id-or-domain> \
  --scope-workloads mail,calendar,contacts,tasks,onedrive,groups
```

Switch active profile:

```bash
mog auth use personal
mog auth whoami
```

Run commands:

```bash
mog mail list --max 20
mog calendar list --from today --to tomorrow
mog onedrive ls --path /
```

## Auth Model

- Separate consumer and enterprise app registrations.
- Multiple saved profiles.
- Exactly one active profile at a time.
- Profile-isolated token/cache storage.
- Enterprise-only app-only mode.
- Interactive `mog auth` wizard for guided setup.
- Progressive delegated consent: command execution requests the minimum required scopes.

App-only login example:

```bash
mog auth login \
  --profile work-app \
  --audience enterprise \
  --mode app-only \
  --client-id <enterprise-client-id> \
  --tenant <tenant-id-or-domain> \
  --app-only-user user@contoso.com \
  --client-secret-env MOG_CLIENT_SECRET
```

## Commands

Top-level groups:

- `mog auth`
- `mog mail`
- `mog calendar`
- `mog contacts`
- `mog groups`
- `mog tasks`
- `mog onedrive`
- `mog config`

Use `--help` at any level:

```bash
mog --help
mog mail --help
mog onedrive put --help
```

## Examples

Mail:

```bash
mog mail list --query "from:alerts@example.com" --max 50
mog mail get <message-id>
mog mail send --to "dev@contoso.com" --subject "Deploy complete" --body "Finished."
# app-only override target user for this command
mog mail list --user user@contoso.com --max 20
```

Calendar:

```bash
mog calendar list --from 2026-02-12 --to 2026-02-19
mog calendar create --subject "Planning" --start "2026-02-13T16:00:00-08:00" --end "2026-02-13T16:30:00-08:00"
```

Contacts:

```bash
mog contacts list --max 100
mog contacts create --display-name "Jane Doe" --email "jane@contoso.com"
```

Groups:

```bash
mog groups list --max 100
mog groups members <group-id>
```

Tasks:

```bash
mog tasks lists
mog tasks list --list <list-id>
mog tasks complete --list <list-id> --task <task-id>
```

OneDrive:

```bash
mog onedrive ls --path /
# resume from a prior next token
mog onedrive ls --page "https://graph.microsoft.com/v1.0/me/drive/root/children?$skiptoken=..."
# equivalent alias
mog onedrive ls --next-token "https://graph.microsoft.com/v1.0/me/drive/root/children?$skiptoken=..."
mog onedrive put ./report.pdf --path /Reports/report.pdf
mog onedrive get /Reports/report.pdf --out ./report.pdf
# app-only profile with explicit target user
mog onedrive ls --user user@contoso.com --path /
```

Pagination resume:

```bash
mog groups list --max 50
# copy next value from JSON output or next-page hint:
mog groups list --page "https://graph.microsoft.com/v1.0/groups?$skiptoken=..."
```

## Output Modes

All terminal output is unstyled plain text (no color/styling pipeline).
Default output remains human-readable table/text.

- `--json`: structured JSON output.
- `--plain`: stable parseable plain output (TSV).

Examples:

```bash
mog mail list --json | jq '.messages[0]'
mog tasks list --plain
```

## Configuration

Configuration and state are stored under the user config directory (platform-specific), including:

- CLI config
- profile metadata
- keyring/keychain backend settings

Secrets and tokens are stored in OS keychain/keyring when available, with secure fallback behavior for headless environments.

## Permissions and Consent

`mogcli` uses least-privilege scopes per command group. Some Graph capabilities differ by account type or auth mode:

- Groups are enterprise/work accounts only.
- `mail`, `contacts`, and `onedrive` support app-only mode through `/users/{id}` routing.
- In app-only mode, set a target user via `--user` or profile default `--app-only-user`.
- `calendar` and `tasks` remain delegated-only and fail fast in app-only mode with explicit guidance.

`mog` help output includes required scopes for each command.

## Exit Codes

- `0`: success
- `1`: runtime/API/auth failure
- `2`: usage/argument/parse error

## Troubleshooting

Show active profile and auth state:

```bash
mog auth whoami
mog auth accounts
```

Enable verbose logging:

```bash
mog --verbose mail list
```

Common fixes:

- Re-auth with delegated bootstrap workloads: `mog auth login --profile <name> --scope-workloads mail,calendar,contacts,tasks,onedrive`
- Switch profile: `mog auth use <profile>`
- Reset session for a profile: `mog auth logout --profile <name>`

## Development

```bash
go test ./...
go run ./cmd/mog --help
```

Repository docs:

- `docs/` for architecture, migration, and contributor notes.
- `opensrc/` for local reference sources used during implementation.

## License

MIT

## Author

- Jared Palmer (https://x.com/jaredpalmer)
