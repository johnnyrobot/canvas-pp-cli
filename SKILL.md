---
name: pp-canvas
description: "The whole Canvas REST API in one Go binary — plus a local store, offline search, and cross-resource commands (roster, at-risk, standings) that no single Canvas endpoint returns. Trigger phrases: `canvas roster for course`, `who is missing work in canvas`, `what do I still need to grade in canvas`, `canvas course standings this term`, `audit canvas enrollments`, `use canvas-pp-cli`, `run canvas cli`."
author: "johnnyrobot"
license: "Apache-2.0"
argument-hint: "<command> [args] | install"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - canvas-pp-cli
    install:
      - kind: go
        bins: [canvas-pp-cli]
        module: github.com/johnnyrobot/canvas-pp-cli/cmd/canvas-pp-cli
---

# Canvas LMS — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `canvas-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install with Go (requires Go 1.26.5 or newer). This installs into `$GOPATH/bin` (default `$HOME/go/bin`), so that directory must be on `$PATH`:
   ```bash
   go install github.com/johnnyrobot/canvas-pp-cli/cmd/canvas-pp-cli@latest
   ```
2. Verify: `canvas-pp-cli --version`
3. Ensure the reported install directory is on `$PATH` for the agent/runtime that will invoke this skill.

If Go is unavailable, download a pre-built binary from https://github.com/johnnyrobot/canvas-pp-cli/releases/latest, put it on `$PATH`, and verify the same way. On macOS clear the quarantine flag first: `xattr -d com.apple.quarantine canvas-pp-cli`.

If `--version` reports "command not found" after install, the runtime cannot see the binary directory on `$PATH`. Do not proceed with skill commands until verification succeeds.

canvas-pp-cli mirrors the full Canvas LMS REST surface as typed, agent-native commands and keeps a local SQLite mirror you can join and search offline. Beyond the endpoint wrappers every SDK ships, it adds joins Canvas never returns directly: 'roster' fuses enrollments, sections, and grades; 'at-risk' and 'to-grade' aggregate submissions across all your courses; 'standings' rolls grades up by term; 'audit-enrollments' finds account anomalies.

## When to Use This CLI

Use canvas-pp-cli when an agent or admin needs to read or change Canvas LMS data from the terminal at scale: pulling rosters and grades, finding missing or ungraded work across many courses, running term-level standings, or driving any of the 1,000+ REST endpoints non-interactively with stable JSON. It is the right tool when the task spans more than one course or joins more than one Canvas resource.

## Anti-triggers

Do not use this CLI for:
- Do not use this CLI for LTI 1.3 tool launches or deep-linking; those are browser/OIDC flows, not REST calls.
- Do not use it to render the Canvas web UI or student-facing pages; it is an API client, not a browser.
- Do not use it for Canvas Data 2 / DAP bulk warehouse extracts; that is a separate batch product, not the /api/v1 REST API.

## Unique Capabilities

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

## Command Reference

To find a command, run `canvas-pp-cli which "<what you want>"`.

To list every resource and the commands under each, run `canvas-pp-cli api` and then `canvas-pp-cli api <resource>`.

To see the flags and options for a command, run `<command> --help`.

### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
canvas-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Canvas Builder mode

Canvas Builder is a macOS app that runs its own copy of Canvas for an instructor's course and opens a folder for an agent to work in. In that folder this CLI runs in Canvas Builder mode: `sandbox = true` in the workspace's `config/config.toml`, or a build stamped for it. `canvas-pp-cli doctor` says whether the mode is on, which course the workspace is, and whether the checks are set up.

Everything goes through Canvas Builder's gateway, which records every change before it sends it, so the instructor can read what happened and undo it.

What the mode refuses, and why:

| Refusal | Why |
|---|---|
| Any Canvas address other than the workspace's gateway | A flag, an environment variable, a redirect, a "next page" link or an upload address that points elsewhere would take the work out of Canvas Builder. |
| Another course | A workspace's key works on its own course only. |
| `roster`, `at-risk`, `to-grade`, `standings`, `audit-enrollments`, `since` | They are built on student records, which Canvas Builder keeps out of its copy of Canvas. These commands are absent from `--help` and from `which`, not offered and then refused. |
| `auth set-token`, `auth logout`, `auth setup` | Canvas Builder manages the workspace's key. |
| A path outside the course workspace folder, on upload or download | Those are the only files this job is about. Use a path inside the folder, such as `materials/`. |
| `feedback` delivery, and anything else that sends data out | In Canvas Builder the CLI talks to Canvas Builder and nothing else. |
| Retrying a write whose outcome is unknown | Through the gateway a retry is a second recorded change, and a retried delete asks the instructor a second time. You get exit 8 instead; read the course and decide. |

A refusal from the gateway is passed to you word for word, with nothing added about where else to look.

### Course scope

| In scope | Out of scope |
|---|---|
| The workspace's own course, and its pages, assignments, quizzes, discussions, announcements, modules, syllabus, files, folders and calendar events | Any other course, and anything that names one |
| Files inside the course workspace folder | Anywhere else on disk |
| The course's own settings and dates | Accounts, users, terms, enrollments, submissions, grades |

### Job labels

Put `--job "<short name of the job>"` on every write. Canvas Builder groups a job's changes under that name, so the instructor reviews them together and undoes them together. A write with no label still goes out — losing the work would cost more than losing the grouping — but you get a note on stderr saying so. Use the same label for every write in one job: `--job "Move to spring 2027"`.

Expect Canvas Builder to ask the instructor before anything destructive. The command waits while they decide, which can take minutes, and an unanswered or declined change comes back as exit 9 with the instructor's answer as the message. A delete is not undoable, so it is always asked about.

Other changes that get asked about, because each of them loses something: an upload that would overwrite a file of the same name, a page saved with an empty body, a syllabus emptied, publishing or concluding the course, deleting a module, replacing an assignment's list of who it is assigned to, and resetting, copying or importing into the course. An upload with `--on-duplicate rename` keeps the file that is there and is not asked about, so use it unless replacing the file is the point.

### Canvas Builder's own commands

| Command | What it is for |
|---|---|
| `canvas-pp-cli check <a11y\|dates\|placeholders\|links\|all>` | Read the course as it is now and report what is wrong with it: the content students read, every date, text left over from a previous term, and the links. `check all` is the last step of every job. |
| `canvas-pp-cli upload <path>` | Put a file from the workspace folder into the course's files in one command, and hand back `embed_src`, the address a page has to use to show it. |
| `canvas-pp-cli download <file_id> --output materials/` | Save a course file into the workspace folder. `--output` takes a folder, where the file keeps the name Canvas has for it, or the name to save it under. |
| `canvas-pp-cli recipes [<name>]` | The order the commands go in for each of the jobs below. |

### Exit codes to expect here

6 means part of a batch failed, 8 means a change may or may not have happened, and 9 means Canvas Builder stopped it. See Exit Codes below.

## Recipes

### Canvas Builder jobs

Each job an agent is sent to a course workspace to do is a recipe: the order the commands go in, and the reason the order matters. Run `canvas-pp-cli recipes` for the list and `canvas-pp-cli recipes <name>` for the steps, and follow the steps rather than this table.

| Recipe | The job |
|---|---|
| `move-to-new-term` | Shift every date in a course: its own start and end, the due dates on every assignment in one batch, the discussions, and the dates written into the text of pages. |
| `accessibility-remediation` | Work through what the accessibility check reports, fixing the markup and leaving the instructor's words alone. |
| `design-review` | Read a whole course and write the instructor a review of how it is put together. Changes nothing. |
| `ai-use-map` | Work out what each graded item says about using AI, then publish one page students can find. |
| `build-from-materials` | Turn files in the workspace folder into course files, a page that uses them, and a module that holds it. |
| `insert-image` | Upload an image and embed it in a page, with alt text, so the accessibility and link checks both pass. |

Every recipe reads before it writes, puts `--job` on each write, leaves `[Check: …]` where a fact is still unknown rather than inventing it, and ends with `canvas-pp-cli check all` before the job is called done.

Two things the recipes spell out and are easy to get wrong on your own:

- `--agent` shortens lists, and a page body is one of the things it leaves out. A read that needs the text — `pages index --include body` — also needs `--select url,title,body`, because `--select` takes precedence over the shortening.
- One `assignments bulk-update` list may name at most 500 assignments, and nothing splits a longer one for you: Canvas Builder refuses the whole list and says to send it as several changes of 500 or fewer. Count the assignments before you send, and for a course with more than 500 write the lists yourself — at most 500 each, the same `--job` label on every one. The instructor is asked to approve each list.

If the course's closure days have not been entered yet, no check is held up, `check dates` by name included. The date check reports one not-checked entry about the course, saying it could not tell whether anything is due on a closure day, and checks the rest of the dates as usual. Report that entry as it stands: a rule nobody could apply is not a rule that passed, and the instructor is the one who can enter the days.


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

## Auth Setup

Canvas uses a per-institution base URL and a Bearer access token. Set CANVAS_BASE_URL to your instance host (e.g. https://canvas.project-remedy.com) and CANVAS_API_TOKEN to a token from Account > Settings > New Access Token. Tokens are user-scoped, so the CLI can only do what your Canvas account can.

Run `canvas-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  canvas-pp-cli account-domain-lookups --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success, and `--ignore-missing` only when a missing delete target should count as success

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal AND no machine-format flag (`--json`, `--csv`, `--compact`, `--quiet`, `--plain`, `--select`) is set — piped/agent consumers and explicit-format runs get pure JSON on stdout.

## Paths and state

Agents should treat the CLI's path resolver as part of the runtime contract:

- Use `--home <dir>` for one invocation, or set `CANVAS_HOME=<dir>` to relocate all four path kinds under one root.
- Use per-kind env vars only when a specific kind must diverge: `CANVAS_CONFIG_DIR`, `CANVAS_DATA_DIR`, `CANVAS_STATE_DIR`, `CANVAS_CACHE_DIR`.
- Resolution order is per-kind env var, `--home`, `CANVAS_HOME`, XDG (`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`), then platform defaults.
- `config` contains settings like `config.toml` and profiles. `data` contains `credentials.toml`, `data.db`, cookies, and auth sidecars. `state` contains persisted queries, jobs, and `teach.log`. `cache` contains regenerable HTTP/cache files.
- Stored secrets live in `credentials.toml` under the data dir. Existing legacy `config.toml` secrets are read for compatibility and leave `config.toml` on the first auth write.
- Run `canvas-pp-cli doctor --fail-on warn` to surface path and credential-location warnings. `agent-context` exposes a schema v4 `paths` block for agents that need the resolved dirs.
Fleet precedence: an inherited per-kind env var overrides an explicit `--home` for that kind. Use `CANVAS_HOME` or per-kind vars as durable fleet levers, and use `--home` only for a single invocation. Relocation is not reversible by unsetting env vars; move files manually before clearing `CANVAS_HOME`, or `doctor` will not find credentials left under the former root.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
canvas-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
canvas-pp-cli feedback --stdin < notes.txt
canvas-pp-cli feedback list --json --limit 10
```

Entries are stored locally as `feedback.jsonl` under the resolved data dir. They are never POSTed unless `CANVAS_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `CANVAS_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
canvas-pp-cli profile save briefing --json
canvas-pp-cli --profile briefing account-domain-lookups
canvas-pp-cli profile list --json
canvas-pp-cli profile show briefing
canvas-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 6 | Part of a batch failed; the rest went through |
| 7 | Rate limited (wait and retry) |
| 8 | Outcome unknown: the change may or may not have happened. Read the course; don't retry |
| 9 | Canvas Builder stopped this. The message says why |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `canvas-pp-cli --help` output
2. **Starts with `install`** → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## Direct Use

1. Check if installed: `which canvas-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   canvas-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `canvas-pp-cli <command> --help`.
