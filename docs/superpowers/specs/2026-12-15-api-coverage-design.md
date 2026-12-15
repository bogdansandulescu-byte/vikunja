# Add API coverage to the PR browser check

The browser check (`scripts/ai-verify/run.mjs`) already reports which changed
frontend lines ran while a test user used the app. This adds the same for the
Go API, plus a short overview of what the API ran during the session.

## How it works

1. The Bunnyshell environment runs a coverage build of Vikunja. It counts which
   Go code runs.
2. Just before the browser session, the script resets the counts. Start-up work
   such as migrations does not count.
3. After the session, the script downloads the counts as a Go coverage profile,
   turns them into a second Cobertura file and gives both files to diff-cover.
4. The PR comment shows frontend and API results side by side, plus a per-package
   table of what the API ran.

## The coverage build

`Dockerfile.coverage` is used only by the Bunnyshell environment. The release
`Dockerfile` does not change.

- Frontend stage: same as the release Dockerfile.
- Backend stage: the official `golang` image (it has gcc, which the cgo SQLite
  driver needs). It runs `go build -cover -covermode=atomic
  -coverpkg=code.vikunja.io/api/... -tags coverage` with the usual version
  ldflags. It also builds Go's `covdata` tool.
- Runtime: `debian:trixie-slim`, because the cgo binary is linked against glibc.
  Runs as uid 1000, like the release image.

`atomic` mode is needed so the counts can be reset while the app runs.

## The private coverage server

`main_coverage.go` sits next to `main.go` and starts with `//go:build coverage`,
so release builds never contain it. It is not an API route.

When the coverage binary starts, it listens on `COVERAGE_ADDR` (default `:9090`):

- `POST /reset` sets all counts to zero (`runtime/coverage.ClearCounters`).
- `GET /profile` writes the counts to a temporary folder, converts them with the
  bundled `covdata textfmt` and returns the text profile.

Port 9090 is declared in `bunnyshell.yaml` but has no public host. The script
reaches it with `bns port-forward`, which needs a Bunnyshell login. There is no
other login on it.

## Script changes

`run.mjs <url> --component <bunnyshell-component-id>`:

1. Starts `bns port-forward 19090:9090` and waits until it answers.
2. Calls `/reset`, runs the browser session as before, then fetches `/profile`.
3. Converts the profile to `out/cobertura-api.xml`. Paths drop the module prefix
   `code.vikunja.io/api/`, so they match `git diff`. A line's count is the highest
   count of the Go blocks that cover it. Lines that hold only closing brackets
   are left out, the same way the frontend side leaves out lines with no code.
4. Writes `out/api-overall.md`: statements run per package during the session.
5. Runs diff-cover with both Cobertura files.

`comment.mjs` reports "X of Y changed lines ran (frontend a of b, API c of d)",
lists unrun lines from both sides, and adds the per-package table.

If the port-forward or the coverage server is not reachable, the script stops
with a clear message. It does not quietly fall back to frontend only.

## Demo PR

A new PR, `demo/ai-verify-2` against `poc/base`, holds:

- the same frontend change as PR #1 (archived count next to "Show archived");
- a change in `CreateUser` (`pkg/user/user_create.go`): spaces around the email
  address are trimmed. The check runs on every sign-up. The branch that trims and
  logs only runs when the address had spaces, which the test user's address
  never has, so it should show as not run.

## How we know it works

The report must show the sign-up check lines as run and the trim-and-log lines as
not run, alongside the frontend result from PR #1 (line 68 not run). If
diff-cover finds no coverage for the Go lines, the path mapping is wrong and gets
fixed, not worked around.
