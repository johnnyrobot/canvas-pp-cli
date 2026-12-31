# Canvas LMS CLI

**The whole Canvas REST API in one Go binary — plus a local store, offline search, and cross-resource commands (roster, at-risk, standings) that no single Canvas endpoint returns.**

canvas-pp-cli mirrors the full Canvas LMS REST surface as typed, agent-native commands and keeps a local SQLite mirror you can join and search offline. Beyond the endpoint wrappers every SDK ships, it adds joins Canvas never returns directly: 'roster' fuses enrollments, sections, and grades; 'at-risk' and 'to-grade' aggregate submissions across all your courses; 'standings' rolls grades up by term; 'audit-enrollments' finds account anomalies.

Created by [@johnnyrobot](https://github.com/johnnyrobot).

## Install

**Prefer to have this done for you?** Skip to [Let your coding agent set this up](#let-your-coding-agent-set-this-up) — paste one prompt and your agent handles install, credentials and verification.

`canvas-pp-cli` is all you need — it's the only binary this project ships. There is deliberately no MCP server; see [Chat apps that can't run commands](#chat-apps-that-cant-run-commands).

### Homebrew

```bash
brew tap johnnyrobot/tap
brew trust johnnyrobot/tap
brew install canvas-pp-cli
```

Recent Homebrew refuses to load formulae from third-party taps until you trust them, so `brew trust` is required — without it `brew install` fails with "Refusing to load formula ... from untrusted tap".

### Go install

Requires Go 1.26.5 or newer:

```bash
go install github.com/johnnyrobot/canvas-pp-cli/cmd/canvas-pp-cli@latest
```

### Pre-built binary

Download a binary for your platform from the [latest release](https://github.com/johnnyrobot/canvas-pp-cli/releases/latest). Builds are published for macOS, Linux and Windows on both amd64 and arm64.

On macOS, clear the Gatekeeper quarantine after downloading:

```bash
xattr -d com.apple.quarantine canvas-pp-cli
```

On Unix, mark it executable:

```bash
chmod +x canvas-pp-cli
```

### From source

```bash
git clone https://github.com/johnnyrobot/canvas-pp-cli.git
cd canvas-pp-cli
make build          # or: go build ./cmd/canvas-pp-cli
```

## Let your coding agent set this up

The fastest path is to hand this to an agent. Paste this into Claude Code, Codex, Antigravity, or any agent that can run shell commands:

> Install the Canvas LMS CLI from https://github.com/johnnyrobot/canvas-pp-cli and set it up for me.
>
> 1. `go install github.com/johnnyrobot/canvas-pp-cli/cmd/canvas-pp-cli@latest` — or, if Go isn't available, download the release archive for my platform and put the binary on my PATH.
> 2. Ask me for my Canvas host and an API token (Account → Settings → New Access Token), then set `CANVAS_BASE_URL` and `CANVAS_API_TOKEN`.
> 3. Verify with `canvas-pp-cli doctor`.
> 4. Read `SKILL.md` from the repo so you know the commands, then show me what `canvas-pp-cli which "students at risk"` returns.
>
> Use the CLI directly from the shell from now on — every command takes `--agent` for JSON output. There is no MCP server to set up.

That's the whole setup. There is no daemon and no config file to register — the CLI is the integration.

## Use with coding agents

**If your agent can run shell commands, just let it run the CLI.** That covers Claude Code, Codex, Google Antigravity, Cursor, Aider, and anything else with terminal access. No wiring, nothing to keep running.

The CLI is built for this. Every command takes `--agent` for JSON plus non-interactive behavior, `--select` to project just the fields you want, and `--dry-run` to show what would happen. Point your agent at `SKILL.md` — it documents all ~1,000 endpoints' worth of commands with worked recipes.

The flow an agent should use is discover, then execute:

```bash
# 1. Find the right command from a plain-English description
canvas-pp-cli which "students at risk of failing"

# 2. Run it
canvas-pp-cli at-risk --course 12345 --since 14d --agent

# 3. Project only what you need, to keep context small
canvas-pp-cli roster 12345 --agent --select students.name,students.current_score
```

`which` exists precisely so an agent never has to hold a thousand endpoints in its head — it searches the command index and returns the handful that match, with a note on when to reach for each.

For repeated analysis, sync once and query locally instead of re-hitting the API:

```bash
canvas-pp-cli sync                    # hydrate the local SQLite mirror
canvas-pp-cli search "late work"      # FTS5 full-text search over synced data
canvas-pp-cli tail                    # stream live changes by polling
```

`search` runs against the local mirror when the API has no search endpoint, and falls back to local automatically on a network failure — so an agent keeps working offline.

### Giving an agent the skill file

`SKILL.md` in this repo is a ready-to-use agent skill. Copy it wherever your agent looks for skills — for Claude Code that's `~/.claude/skills/`, for others check their docs — or just tell the agent to read it from the repo.

## Chat apps that can't run commands

Not supported, by design. `canvas-pp-cli` is the only binary this project ships, and it needs a shell.

Earlier releases included a companion MCP server (`canvas-pp-mcp`) for Claude Desktop and ChatGPT Desktop. It has been removed. If you are on a host with no terminal, use a shell-capable agent instead — see [Use with coding agents](#use-with-coding-agents).

## Authentication

Canvas uses a per-institution base URL and a Bearer access token. Set CANVAS_BASE_URL to your instance host (e.g. https://your-school.instructure.com) and CANVAS_API_TOKEN to a token from Account > Settings > New Access Token. Tokens are user-scoped, so the CLI can only do what your Canvas account can.

## Quick Start

```bash
# Verify config and connectivity before anything else (works without a token).
canvas-pp-cli doctor --dry-run


# List your courses as JSON to grab a course_id to work with.
canvas-pp-cli courses index --agent


# Unified roster for a course: enrollments + sections + scores in one table.
canvas-pp-cli roster 12345 --agent


# Students with missing or late work in the last two weeks.
canvas-pp-cli at-risk --course 12345 --since 14d --agent

```

## Unique Features

These capabilities aren't available in any other tool for this API.

### Cross-resource joins

- **`roster`** — One table of every student in a course with section, login/SIS ID, role, current and final score, and missing-work count.

  _Reach for this instead of paging three endpoints when you need a complete per-student course view in one call._

  ```bash
  canvas-pp-cli roster 12345 --agent
  ```
- **`at-risk`** — Ranked list of students with missing, late, or unsubmitted work across one or all of an instructor's courses, time-windowed.

  _Use this for early-alert outreach; it is the one call that answers 'who is falling behind right now'._

  ```bash
  canvas-pp-cli at-risk --all-my-courses --since 14d --agent
  ```
- **`to-grade`** — A single oldest-first queue of every submitted-but-ungraded item across the instructor's courses, with student, assignment, and points.

  _Pick this to plan a grading session across courses without opening each gradebook._

  ```bash
  canvas-pp-cli to-grade --all-my-courses --sort oldest --agent
  ```

### Local snapshots that compound

- **`since`** — A 'what changed' digest of new submissions, new announcements, and new enrollments since a time window.

  _Use this for a standup-style digest of course activity over a window the API cannot query directly._

  ```bash
  canvas-pp-cli since 24h --course 12345 --agent
  ```

### Admin rollups

- **`standings`** — Grade-distribution and pass/fail/DFW rollups computed locally across every course in a term, drillable by section or course.

  _Reach for this for term-level reporting that joins enrollments, submissions, and courses no single endpoint combines._

  ```bash
  canvas-pp-cli standings --term 7 --by course --agent
  ```
- **`audit-enrollments`** — Flags enrollment anomalies in an account: students with no submissions, teacher-less courses, and concluded-but-active users.

  _Use this for compliance and cleanup sweeps before a term rolls over._

  ```bash
  canvas-pp-cli audit-enrollments --account 1 --orphans --agent
  ```
- **`course-import`** — Imports a course package (.imscc / .zip) into a course end to end: creates the content migration, uploads the file, confirms the upload, and waits for the import to finish. Retries a failed upload with a fresh token, and refuses to start while another import on the course is still active.

  _Use this instead of `canvas-pp-cli content-migrations create-2` plus a hand-rolled upload. A skipped confirm step leaves the migration stuck in pre_processing, and that blocks every later import on the course for hours._

  ```bash
  canvas-pp-cli course-import 259 ./course-export.imscc --agent
  ```

## Recipes

### Canvas Builder jobs

In Canvas Builder mode — the mode the CLI runs in inside a course workspace opened by the Canvas Builder app — each job is a recipe: the order the commands go in, and the reason the order matters.

```bash
canvas-pp-cli recipes                     # the six jobs
canvas-pp-cli recipes move-to-new-term    # the steps, with an example line for each
```

| Recipe | The job |
|---|---|
| `move-to-new-term` | Shift every date in a course: its own start and end, the due dates on every assignment in one batch, the discussions, and the dates written into the text of pages. |
| `accessibility-remediation` | Work through what the accessibility check reports, fixing the markup and leaving the instructor's words alone. |
| `design-review` | Read a whole course and write the instructor a review of how it is put together. Changes nothing. |
| `ai-use-map` | Work out what each graded item says about using AI, then publish one page students can find. |
| `build-from-materials` | Turn files in the workspace folder into course files, a page that uses them, and a module that holds it. |
| `insert-image` | Upload an image and embed it in a page, with alt text, so the accessibility and link checks both pass. |

Every recipe reads before it writes, puts `--job` on each write so the instructor can undo the job as one thing, leaves `[Check: …]` where a fact is still unknown rather than inventing it, and ends with `canvas-pp-cli check all` before the job is called done.

### Course roster as JSON for an agent

```bash
canvas-pp-cli roster 12345 --agent --select students.name,students.section,students.current_score
```

Narrows the joined roster to just the fields an agent needs, keeping token use low.

### Cross-course grading queue

```bash
canvas-pp-cli to-grade --all-my-courses --sort oldest --agent
```

One oldest-first list of everything you still owe a grade on, across every course you teach.

### Find a student across courses

```bash
canvas-pp-cli search "Jordan" --type user --agent
```

Offline full-text search over the synced local store finds people without an API round-trip.

### Privacy-safe at-risk export

```bash
canvas-pp-cli at-risk --course 12345 --since 7d --anonymize --agent
```

Hashes names and drops SIS/login IDs so the list is safe to hand to an AI assistant.

### Enroll a student via the typed endpoint

```bash
canvas-pp-cli enrollments create 12345 --enrollment-user-id 987 --enrollment-type StudentEnrollment --dry-run
```

Preview the request first; drop --dry-run to enroll. Every one of the 1,042 endpoints is reachable this way.

## Usage

Run `canvas-pp-cli --help` for the full command reference and flag list.

## Paths & environment variables

This CLI separates local files into four path kinds:

| Kind | Contents |
|------|----------|
| `config` | User-editable settings such as `config.toml` and saved profiles |
| `data` | Durable local data: `credentials.toml`, `data.db`, cookies, browser-session proof files, and other auth sidecars |
| `state` | Runtime state such as persisted queries, jobs, and `teach.log` |
| `cache` | Regenerable HTTP/cache files |

Each kind resolves independently. The ladder is:

1. Per-kind env var: `CANVAS_CONFIG_DIR`, `CANVAS_DATA_DIR`, `CANVAS_STATE_DIR`, or `CANVAS_CACHE_DIR`
2. `--home <dir>` for this invocation
3. `CANVAS_HOME` for a flat relocated root
4. XDG env vars: `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`
5. Platform defaults matching existing installs

For containers and agent sandboxes, prefer a single relocated root:

```bash
export CANVAS_HOME=/srv/canvas
canvas-pp-cli doctor
```

Under `CANVAS_HOME=/srv/canvas`, the four dirs resolve to `/srv/canvas/config`, `/srv/canvas/data`, `/srv/canvas/state`, and `/srv/canvas/cache`.

Precedence matters in fleets: an ambient per-kind variable such as `CANVAS_DATA_DIR` overrides an explicit `--home` for that kind. Use `CANVAS_HOME` or the per-kind variables for durable fleet relocation; treat `--home` as the weaker per-invocation lever.

Relocation is one-way. Unsetting `CANVAS_HOME` does not move files back to platform defaults, and `doctor` cannot find credentials left under a former root. Move the files manually before unsetting relocation variables.

Existing installs keep working because the platform-default rung matches the legacy layout. On the first auth write, stored secrets leave `config.toml` and are consolidated into `credentials.toml` under the data directory. Run `canvas-pp-cli doctor --fail-on warn` to check path and credential-location warnings in automation.

## Commands

To find a command, run `canvas-pp-cli which "<what you want>"`.

To list every resource and the commands under each, run `canvas-pp-cli api` and then `canvas-pp-cli api <resource>`.

To see the flags and options for a command, run `<command> --help`.

The CLI ships 122 resources and 1,042 endpoint commands.

## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
canvas-pp-cli account-domain-lookups

# JSON for scripting and agents
canvas-pp-cli account-domain-lookups --json

# Filter to specific fields
canvas-pp-cli account-domain-lookups --json --select id,name,status

# Dry run — show the request without sending
canvas-pp-cli account-domain-lookups --dry-run

# Agent mode — JSON + compact + no prompts in one flag
canvas-pp-cli account-domain-lookups --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries and `--ignore-missing` to delete retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Health Check

```bash
canvas-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Run `canvas-pp-cli doctor` to see the resolved config, data, state, and cache directories. The platform-default config path is `~/.config/canvas-pp-cli/config.toml`; `--home`, `CANVAS_HOME`, and per-kind env vars can relocate it.

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `CANVAS_API_TOKEN` | per_call | Yes | Set to your API credential. |
| `CANVAS_ACCESS_TOKEN` | per_call | Yes | Set to your API credential. |

### agentcookie (optional)

If you use agentcookie to sync secrets across machines, this CLI auto-adopts agentcookie-managed credentials with no extra setup. When the daemon writes to this CLI's config, `canvas-pp-cli doctor` reports `agentcookie: detected` and `auth-status` labels the source as `agentcookie`. Skip this section if you don't use agentcookie - the CLI works the same as any other.

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `canvas-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $CANVAS_API_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific

- **401 Unauthorized on every call** — Set CANVAS_API_TOKEN to a valid access token and confirm CANVAS_BASE_URL points at your institution's Canvas host.
- **Wrong instance / 404 on valid IDs** — Canvas is per-institution; set CANVAS_BASE_URL to your host (not canvas.instructure.com) so paths resolve against the right tenant.
- **403 / rate-limit on large syncs** — Canvas meters by request cost; lower throughput with --rate-limit 5 or sync fewer resources at a time.
- **roster / at-risk return empty** — Run 'canvas-pp-cli sync --resources courses,enrollments,users,submissions' first to populate the local mirror.

---

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**ucfopen/canvasapi**](https://github.com/ucfopen/canvasapi) — Python (656 stars)
- [**gqmaguirejr/Canvas-tools**](https://github.com/gqmaguirejr/Canvas-tools) — Python (100 stars)
- [**DMontgomery40/mcp-canvas-lms**](https://github.com/DMontgomery40/mcp-canvas-lms) — TypeScript (99 stars)
- [**dbosk/canvaslms**](https://github.com/dbosk/canvaslms) — Python (80 stars)
- [**vishalsachdev/canvas-mcp**](https://github.com/vishalsachdev/canvas-mcp) — Python (80 stars)
- [**KTH/canvas-api**](https://github.com/KTH/canvas-api) — TypeScript (40 stars)
- [**mbund/canvas-cli**](https://github.com/mbund/canvas-cli) — Rust (30 stars)
- [**instructure/pandarus**](https://github.com/instructure/pandarus) — Ruby (30 stars)

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
