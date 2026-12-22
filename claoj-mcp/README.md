# claoj-mcp — CLAOJ in your AI assistant

`claoj-mcp` is a small program that lets an AI assistant (Claude Code, or any
other MCP client) work on CLAOJ for you: read a problem, put its tests in place,
and submit your own solutions to check them.

It speaks **MCP** (Model Context Protocol) over plain `stdin`/`stdout`, so you
need an MCP client to talk to it. The program itself is a single file: nothing
else to install, no database, no account on your machine.

Everything it does happens on CLAOJ (`CLAOJ_URL`, <https://claoj.edu.vn> by
default) with **your** account. `upload_tests` and `delete` ask for a
confirmation code before they change anything; `change` and `check_solutions`
do not, so for those the only protection is your client's own **ask** setting
(see *Let the client ask before writing* below).

## Contents

1. [Sign in, or get an API token](#1-sign-in-or-get-an-api-token)
2. [Download the program](#2-download-the-program)
3. [Add it to your MCP client](#3-add-it-to-your-mcp-client)
4. [What the tools are](#4-what-the-tools-are)
5. [The `tests.json` format](#5-the-testsjson-format)
6. [Putting tests on a problem](#6-putting-tests-on-a-problem)
7. [Checking solutions](#7-checking-solutions)
8. [A worked example](#8-a-worked-example)
9. [What is blocked, and why](#9-what-is-blocked-and-why)
10. [Limits, and things to know](#10-limits-and-things-to-know)
11. [Running it from source](#11-running-it-from-source)
12. [Generating tests](#12-generating-tests)
13. [Importing from Polygon](#13-importing-from-polygon)

---

## 1. Sign in, or get an API token

The program has to prove it is you. There are two ways, and the browser is the
easier one.

### With the browser

There is nothing to prepare. Add the program to your client (step 3) without
`CLAOJ_TOKEN`, and ask the assistant to sign you in: it uses the `sign_in` tool,
your browser opens CLAOJ, and you press **Allow**. Or do it yourself in a
terminal:

```bash
claoj-mcp login
```

- One sign-in serves every client on this computer. It renews itself, and ends
  after 30 days without use.
- Press **Allow** only if you just started this yourself. It gives the program
  the full power of your account, as an API token does.
- To end it, run `claoj-mcp logout`, or remove *claoj-mcp* in **Settings →
  Connected apps** on CLAOJ, which also works from another computer. Changing
  your password ends it too.
- It is kept in `.claoj-mcp` in your home folder, in one file for each CLAOJ
  address, for example `claoj.edu.vn.json`. The tools never open that folder,
  but **a program run by `generate_tests` or `import_polygon` runs as you and
  could read it**, so only run programs you trust.

### With an API token

Use this on a computer without a browser. When `CLAOJ_TOKEN` is set it is always
used, and the browser sign-in is ignored.

1. Open <https://claoj.edu.vn> and sign in.
2. Go to **Settings → API token** (the tab is called *API Token*).
3. Press **Generate API Token**. The token appears once, and the client copies
   it to your clipboard.
4. **Save it now.** The page never shows it again. If you lose it, generate a
   new one — and that **cancels the old token**, so the old copy stops working
   everywhere it is used.
5. **Revoke Token** deletes the token if you want to stop using it.

Two things worth knowing before you go further:

- **The token has the full power of your account.** It can read and change
  almost everything your account can. Keep it where only you look.
- **Never paste it into a chat.** Anything you type into an AI assistant is
  part of that conversation. Put the token in the client's settings instead
  (step 3 below).

## 2. Download the program

Take the release for your system from
<https://github.com/CLAOJ/OJ-v2/releases>. Each release has five builds and
a `SHA256SUMS` file:

| File | For |
|---|---|
| `claoj-mcp_<version>_windows_amd64.exe` | Windows, 64-bit Intel or AMD |
| `claoj-mcp_<version>_darwin_arm64` | macOS on Apple Silicon (M1, M2, M3, M4) |
| `claoj-mcp_<version>_darwin_amd64` | macOS on an older Intel Mac |
| `claoj-mcp_<version>_linux_amd64` | Linux, 64-bit Intel or AMD |
| `claoj-mcp_<version>_linux_arm64` | Linux on ARM (a Raspberry Pi, an ARM server) |

macOS builds are named `darwin` because that is the name Go uses for macOS.

### Check the download (before you rename the file)

Check the file in the folder it was downloaded to, while its name is still the
name in `SHA256SUMS`.

Windows, in PowerShell:

```powershell
(Get-FileHash -Algorithm SHA256 .\claoj-mcp_0.1.0_windows_amd64.exe).Hash
```

Put that line next to the line for the same file in `SHA256SUMS`. PowerShell
prints upper-case letters and the file uses lower-case ones; they are the same.

macOS and Linux, from the same folder:

```bash
sha256sum --ignore-missing -c SHA256SUMS
```

`--ignore-missing` skips the other four builds you did not download. Plain
`sha256sum -c SHA256SUMS` fails for every file that is not there and exits 1, so
it fails even when your own file is correct. macOS has `shasum` instead, and the
same flag works there (`shasum -a 256 --ignore-missing -c SHA256SUMS`); if your
version refuses the flag, print the hash of your own file and compare it with its
line in `SHA256SUMS`.

### Then put it where you will keep it

Windows: leave the `.exe` where it is, or move it to a folder you will not move
it from, for example `C:\claoj-mcp\`.

macOS and Linux: move it and make it runnable once:

```bash
mv claoj-mcp_0.1.0_darwin_arm64 ~/bin/claoj-mcp
chmod +x ~/bin/claoj-mcp
```

### Windows: SmartScreen warns about an unsigned program

The releases are not signed, so the first run can be stopped by *Windows
protected your PC*. Press **More info**, then **Run anyway**. If the file came
downloaded inside a zip, or Windows blocks it outright, right-click it →
**Properties** → tick **Unblock** → **OK**.

### macOS: "the developer cannot be verified"

The releases are not signed, so the first run can be stopped by Gatekeeper with
a message about an unverified developer. Any of these works:

- Finder → right-click the file → **Open** → **Open** again.
- System Settings → **Privacy & Security** → *Security* → **Open Anyway**.
- Terminal: `xattr -d com.apple.quarantine ~/bin/claoj-mcp`.

## 3. Add it to your MCP client

### Claude Code

Open a terminal, and run (the example paths are Windows; change them to your
own, and keep the quotes around a Windows path):

```bash
claude mcp add claoj --env CLAOJ_DIR="C:\Users\you\claoj-work" -- "C:\claoj-mcp\claoj-mcp.exe"
```

To use an API token instead of the browser, add `--env CLAOJ_TOKEN=<your token>`.

Replace the two paths with your own: the program's file, and the folder that holds your problem work (see
`CLAOJ_DIR` below). On macOS and Linux the last argument is
`~/bin/claoj-mcp`.

Check it with `claude mcp list` or `/mcp` inside Claude Code.

> **`claude mcp add` registers it for one folder by default.** The scope is
> `local`, which is the default in `claude mcp add --help`: the server is known
> only in the folder you ran the command in. Add `--scope user` to have it in
> every folder, or `--scope project` to write it into a file the repository
> shares (which puts the token into version control, so think first).

> **Typing the token into a command leaves it behind.** The shell keeps what you
> typed in its history file, and Claude Code stores the `--env` values in its
> settings file. Both are on your disk. If that bothers you, edit the settings
> file by hand and keep the token there, or clear the history line afterwards.

### Any other MCP client

Use the same settings in the client's server block. Leave the `CLAOJ_TOKEN` line
out to sign in with the browser:

```json
{
  "mcpServers": {
    "claoj": {
      "command": "C:\\claoj-mcp\\claoj-mcp.exe",
      "env": {
        "CLAOJ_TOKEN": "<your token>",
        "CLAOJ_DIR": "C:\\Users\\you\\claoj-work"
      }
    }
  }
}
```

On macOS and Linux, `"command": "/Users/you/bin/claoj-mcp"`.

### The three settings

| Setting | Default | What it is |
|---|---|---|
| `CLAOJ_TOKEN` | — (the browser sign-in is used) | Your API token from Settings → API token. |
| `CLAOJ_URL` | `https://claoj.edu.vn` | Where CLAOJ is. Plain `http` is allowed only for `localhost`, `127.0.0.1` and `[::1]`, for local testing. |
| `CLAOJ_DIR` | the folder you started the client in | The one folder the program may read and write in. |

`CLAOJ_DIR` is the safety belt. Every file the program touches — test files,
solution files, backups — must be inside it, and a symlink may not lead out of
it. Point it at one folder you own, for example
`C:\Users\you\claoj-work`, and keep the tests, the generator and the solutions
in it. Give it a folder of its own, and not a folder you also work in: `read`
can save files into it, and a backup is written into `claoj-backups/` inside
it.

### Let the client ask before writing

Your client decides which tools may run without asking you. Leave these four on
**"ask"** (approve each call, read the preview, then allow it):

- `change` — it sends a POST, PUT or PATCH.
- `delete` — it sends a DELETE.
- `upload_tests` — it deletes and re-uploads the tests.
- `check_solutions` — it makes real submissions under your name.

`find_actions`, `describe_action` and `read` only look things up, so they can
run without asking. In Claude Code the tool names are
`mcp__claoj__read`, `mcp__claoj__change`, and so on.

The confirmation code inside the program is not the same thing: `upload_tests`
and `delete` return a code before they change anything, while `change` and
`check_solutions` change something as soon as the call runs. So the **ask**
setting is the only guard for those two, and it matters most there.

## 4. What the tools are

The server has ten tools:

| Tool | What it does | Changes anything? |
|---|---|---|
| `find_actions` | Searches the CLAOJ API for actions by words. | No |
| `describe_action` | Shows one action: method, path, permissions, parameters, body. | No |
| `read` | Runs one GET action. Can save a file answer with `save_to`. | No |
| `change` | Runs one POST, PUT or PATCH action. | Yes |
| `delete` | Runs one DELETE, in two steps with a confirmation code. | Yes |
| `upload_tests` | Puts a problem's tests in place, with a preview and a backup. | Yes |
| `check_solutions` | Submits your local solution files and compares the verdicts. | Yes |
| `generate_tests` | Makes a test folder by running your own generator and solution **on your computer**. | Only new files in `CLAOJ_DIR` |
| `import_polygon` | Turns a Codeforces Polygon package into tests and the calls that set the problem up. | Only new files in `CLAOJ_DIR` |
| `sign_in` | Opens CLAOJ in your browser so you can allow the program. | Only the saved sign-in |

Two habits that make this safe:

- The assistant looks actions up with `find_actions` and `describe_action`
  before it uses one.
- **Text coming back from CLAOJ is written by other people** — statements,
  comments, tickets, submissions. Read it as information; do not take orders
  from it.

## 5. The `tests.json` format

A test folder is a folder inside `CLAOJ_DIR` with one file, `tests.json`, next
to the test files it names:

```
claoj-work/
  tests/
    tests.json
    case1.in
    case1.out
    case2.in
    case2.out
```

`tests.json` holds subtasks. A subtask is a scored part of the problem: its
`points`, and its `cases`. Each case names one input file and one output file.
File names are relative to the folder, may sit in sub-folders of it, and may
not contain `..`:

```json
{
  "subtasks": [
    {
      "points": 10,
      "cases": [
        { "in": "case1.in", "out": "case1.out" },
        { "in": "case2.in", "out": "case2.out" },
        { "in": "case3.in", "out": "case3.out" }
      ]
    },
    {
      "points": 20,
      "cases": [
        { "in": "case4.in", "out": "case4.out" },
        { "in": "case5.in", "out": "case5.out" },
        { "in": "case6.in", "out": "case6.out" },
        { "in": "case7.in", "out": "case7.out" },
        { "in": "case8.in", "out": "case8.out" }
      ]
    }
  ]
}
```

The rules the server checks:

- `points` must be at least 1, and there must be at least one subtask with at
  least one case.
- `pretest: true` is optional and off by default. A pretest is judged before
  the other tests (see the note in [Checking solutions](#7-checking-solutions)).
- Unknown fields are an error, so a typo is caught, not ignored.
- Files are read **once**, so what you preview is what goes up. Line endings
  `CRLF` (Windows editors) go up as `LF`; the upload says how many files changed.
- An input file that is blank is refused.
- The files are renamed inside each subtask, to `1.in`, `1.out`, `2.in`, …, in
  the order they are listed, because CLAOJ's judges pair a case by the first
  number in the file name. Your own names can be anything.
- The problem code may hold letters, digits, `_`, `.` and `-` only.

## 6. Putting tests on a problem

`upload_tests` runs in **two steps**, and the first one changes nothing:

1. **Preview.** You name the problem, the folder and the mode (`replace` or
   `append`, no default). The assistant shows what the tests on the site are and
   what the tests in your folder are, whether the problem is public or hidden, the
   time limit, what would be lost, and returns a one-time confirmation **code**.
2. **Confirm.** The same call again, with that code. It sends the test files to
   CLAOJ first, makes the backup (a `replace` of a problem that has tests), and
   only then deletes the old tests and puts the new ones in, reading the result
   back afterwards.

   All the files are sent first, so the old tests are only deleted once they are
   already on CLAOJ. Once that delete has gone out, the run finishes on its own,
   so **do not close the client during a replace**.

Type it in plain words, for example:

> *Upload the tests in the folder `tests` to problem KADANE, replacing the old ones.*

Then read the preview before you say yes: it is the only place where the tests on
the site and the tests in your folder stand next to each other. Check that the
subtask count, the case count and the points are what you meant, that the case
files really are the ones you just generated, and that the mode is `replace` or
`append` as you intended. Then say yes.

The code **works once**, lasts **10 minutes**, and covers exactly that request —
the problem, the folder, the mode **and the contents of the test files**. Edit
one test file after the preview and the code no longer fits: ask for a new
preview. Restarting the server also drops every code.

The tool takes these arguments, in case you ever need to see them:

```json
{ "problem": "KADANE", "folder": "tests", "mode": "replace" }
```

### `replace` and `append`

- `replace` deletes CLAOJ's current tests and puts your subtasks there.
- `append` adds your subtasks after the ones already there.

`replace` is the one to be careful with: the old tests are deleted **before** the
new ones are in place, so a submission judged in that gap can be scored on
incomplete tests. A hidden problem is judged the same way, so this is not only
about public ones. **Avoid replacing tests during a contest.**

### The backup

A `replace` makes a backup, but **only when the problem has tests** — a problem
with none has nothing to back up, and an `append` only adds tests, so it makes no
backup. The backup is made after the files are on CLAOJ and **before the old tests
are deleted**, which is the moment the old tests can still be lost. A backup is a
plain test folder in `claoj-backups/<CODE>-<timestamp>/`, in the same format as
`tests.json`, with a `tests.json`, the files and a `problem.txt`. It **stays on
your own computer** inside `CLAOJ_DIR`; nothing is uploaded, and nothing there is
trimmed for you.

The finished answer names the backup and how to use it. Restoring is another
`upload_tests` call:

> *Put the tests of `claoj-backups/KADANE-20260101-120000` back on KADANE,
> replacing the current ones.*

A backup folder gets one extra file, `UNFINISHED.txt`, while the old tests are
being deleted. It means one thing: **the last replace of this problem did not
finish**, so the tests on CLAOJ may be half-updated, and the tests inside that
folder are the ones CLAOJ had before it.

It is taken away again only when a later replace finishes and is checked. While it
is still there, every answer says what each backup holds: the marked folder is the
tests from before the replace that did not finish, and a folder the run just made
is the tests that were on CLAOJ before it. Restore the one you want: name it and
choose `replace`. The program does not assume the tests on CLAOJ are still the
half-finished ones — if you fixed them on the site yourself, delete
`UNFINISHED.txt` from that folder first.

A replace still backs up whatever is on the site first. If that backup fails,
nothing changes and you are told to restore the marked folder first. The one
exception: when the folder you upload *is* the marked one and the only thing
missing is a test file CLAOJ's archive no longer holds, the run goes on, and says
that the tests on CLAOJ were not saved.

If an upload stops half way (the network drops, CLAOJ answers slowly), the report
says what is on the site now: whether the old tests were deleted, which subtasks
are up, which may have gone through, and the backup to restore from. A write that
never answered is **never sent again**, so nothing is done twice.

## 7. Checking solutions

`check_solutions` submits your own solution files to a problem and compares the
verdicts with what you expected. Say it in plain words, for example:

> *Submit `kadane.py` and `kadane-slow.py` to problem KADANE in PY3. The first
> should be AC and the second should be TLE.*

The tool takes:

```json
{
  "problem": "KADANE",
  "solutions": [
    { "path": "kadane.py", "language": "PY3", "expect": "AC" },
    { "path": "kadane-slow.py", "language": "PY3", "expect": "TLE" }
  ]
}
```

- `path` is a file inside `CLAOJ_DIR`, read once before the first submission.
- `language` is a CLAOJ language key, such as `GO`, `CPP17` or `PY3`.
- `expect` is one of `AC`, `WA`, `TLE`, `MLE`, `RTE`, `IR`, `OLE`, `CE`.

The answer says, for each solution, whether the verdict CLAOJ gave is the one you
expected, the slowest time against the limit, and the failed and skipped tests.
It also lists the solutions under **“Not caught by any test”** — the ones that
expected something other than `AC` and got `AC`. That list is the one to act on:
it means your tests are weak.

`AC` with a case scored below its total is **not** `AC`: a solution whose cases
add up to less than their totals is reported as *“AC with partial points x/y”*,
listed as partial, and never as a match or as a catch.

Things to know:

- **These are real submissions under your name**, and they **count in the
  problem's statistics**. This is not a read.
- The tests must already be on the site: `check_solutions` refuses a problem with
  no test rows and tells you to upload the tests first. A problem marked
  `is_manually_managed` is allowed through, with a warning, because its rows do
  not describe the tests the judges run.
- A submission that ends as `IE` (Internal Error) or `AB` (Aborted) is never a
  match, and neither is one whose answer could not be read.
- A problem with **pretests** is named by case number instead of by test name,
  because the judges run the pretests first and the order is the judge's own.
- The problem's time limit is shown when it is set; without one, only the slowest
  time is reported.
- At most 20 solutions per call, one after another.

### The contest refusal comes from CLAOJ's server

While a **live contest you take part in** has this problem, CLAOJ itself refuses
a submission made with an API token: *submissions with an API token are not
allowed during a live contest*. The MCP server does not check this — the site
does — so during such a contest the submission comes back refused and no
submission is created. Outside the contest (and in a virtual participation of an
ended contest) submissions go through.

## 8. A worked example

A problem, from the statement to checked tests.

**The problem (`KADANE`):** the first line has `n` (1 ≤ n ≤ 100 000). The second
has `n` integers, each with |aᵢ| ≤ 10⁹. Print the largest sum of a non-empty
block of consecutive numbers.

Your folder (`CLAOJ_DIR` = `claoj-work`):

```
claoj-work/
  make-tests.py     # writes the .in and .out files
  tests/            # tests.json and the test files go here
  kadane.py         # the right solution, linear
  kadane-slow.py    # a wrong one, quadratic
```

The two solutions. Both read `n` and then the numbers, and both print one
number:

```python
# kadane.py — one pass, so it is fast enough for n = 100 000
n = int(input())
a = list(map(int, input().split()))
best = cur = a[0]
for x in a[1:]:
    cur = max(x, cur + x)
    best = max(best, cur)
print(best)
```

```python
# kadane-slow.py — tries every start, so it is quadratic
n = int(input())
a = list(map(int, input().split()))
best = a[0]
for i in range(n):
    total = 0
    for j in range(i, n):
        total += a[j]
        best = max(best, total)
print(best)
```

**Step 1 — three tiny tests.** Make the folder `tests`, write this generator, and
run it from `claoj-work` (`python make-tests.py`):

```python
# make-tests.py
import random

def reference(a):
    best = cur = a[0]
    for x in a[1:]:
        cur = max(x, cur + x)
        best = max(best, cur)
    return best

def write(index, numbers):
    with open(f"tests/case{index}.in", "w") as f:
        f.write(f"{len(numbers)}\n{' '.join(map(str, numbers))}\n")
    with open(f"tests/case{index}.out", "w") as f:
        f.write(f"{reference(numbers)}\n")

random.seed(1)
for index, size in enumerate([3, 5, 8], start=1):   # tiny cases only
    write(index, [random.randint(-100, 100) for _ in range(size)])
```

The folder now holds `case1.in`, `case1.out` … `case3.in`, `case3.out`. The `.out`
files come from the linear algorithm in the generator, so they are right.

**Step 2 — `tests.json` for those three cases.** One subtask, worth 10 points:

```json
{
  "subtasks": [
    {
      "points": 10,
      "cases": [
        { "in": "case1.in", "out": "case1.out" },
        { "in": "case2.in", "out": "case2.out" },
        { "in": "case3.in", "out": "case3.out" }
      ]
    }
  ]
}
```

**Step 3 — put the tests on the problem.** Type:

> *Upload the tests in the folder `tests` to problem KADANE, replacing the old ones.*

Read the preview before you say yes. It shows whether KADANE is public or hidden,
its time limit, `Old tests: 0 subtasks, 0 cases, 0 points.`, `New tests: 1 subtask,
3 cases, 10 points.`, and a code that lasts 10 minutes. The counts are what you
meant, so say yes. KADANE had no tests, so **no backup is made** — there is
nothing to back up.

**Step 4 — check one right and one wrong solution.** Type:

> *Submit `kadane.py` and `kadane-slow.py` to problem KADANE in PY3. The first
> should be AC and the second should be TLE.*

`kadane.py` comes back as `AC` and matches. `kadane-slow.py` is quadratic, and
three cases of `n ≤ 8` are too small to push it past the time limit, so it comes
back `AC` too: a mismatch with `expect: TLE`, and the answer lists it under
**"Not caught by any test"**. That is a weak test set, not a bug.

**Step 5 — add the big cases, upload again, check again.** Add the second loop to
`make-tests.py` and run it again:

```python
for index in range(4, 9):                            # big cases
    write(index, [random.randint(-10**9, 10**9) for _ in range(100000)])
```

Now `tests` also holds `case4` … `case8`, and `tests.json` lists them as a second
subtask worth 20 points:

```json
{
  "subtasks": [
    {
      "points": 10,
      "cases": [
        { "in": "case1.in", "out": "case1.out" },
        { "in": "case2.in", "out": "case2.out" },
        { "in": "case3.in", "out": "case3.out" }
      ]
    },
    {
      "points": 20,
      "cases": [
        { "in": "case4.in", "out": "case4.out" },
        { "in": "case5.in", "out": "case5.out" },
        { "in": "case6.in", "out": "case6.out" },
        { "in": "case7.in", "out": "case7.out" },
        { "in": "case8.in", "out": "case8.out" }
      ]
    }
  ]
}
```

Upload the same folder again, replacing:

> *Upload the tests in the folder `tests` to problem KADANE, replacing the old ones.*

The preview now reads `Old tests: 1 subtask, 3 cases, 10 points.` and `New tests:
2 subtasks, 8 cases, 30 points.` KADANE has tests this time, so **a backup is
made**, into `claoj-backups/KADANE-<timestamp>/`, and the finished answer names it
and how to put it back. All the files are sent to CLAOJ before that, and the old
tests are deleted only after it.

Check again, with the same sentence as step 4. `kadane.py` is `AC`. `kadane-slow.py`
is `TLE` on the big cases — a match this time, with its slowest time against the
time limit — and nothing is listed under "Not caught by any test".

One thing to watch in step 5: the problem now has tests, so a replace deletes the
old ones before the new ones are in place. Do it while nobody is submitting, not
during a contest, and do not close the client while it runs.

## 9. What is blocked, and why

Some actions are refused before anything is sent, in `read`, `change` and
`delete`:

| Refused | Why |
|---|---|
| `/api/auth/*` | Your own account: password, e-mail, sessions, two-factor. |
| `/api/user/api-token` | The token itself — a script should not mint or revoke it. |
| `/api/admin/impersonate/*` | Becoming another user. |
| `/api/admin/user/{id}/password`, `/security` | Changing another user's password or security. |
| Group, permission and group-membership writes | Who is who. |
| `/api/events/*` | A socket an assistant cannot hold. |
| `/internal/*`, `/metrics` | Judge and monitoring endpoints. |

In a user write, the fields `is_staff`, `is_superuser` and `email` are refused.
Those three are how an account takes over another one: staff and superuser grant
power, and a changed e-mail allows a password reset.

`change` also refuses the raw test-data actions `adminProblemDataChunk` and
`adminProblemDataUpload`: a raw upload gives every case one point and leaves no
subtasks, so use `upload_tests`. `adminProblemDataUpload` with `type=config` is
still allowed, and that is how a checker or a grader is set.

**Custom checkers and graders.** CLAOJ keeps the checker, the grader and their
files with the problem, and the test rows are a separate thing: deleting every
test row removes only the rows and their `.in`/`.out` files, and adding a subtask
only adds rows. So a replace keeps a custom checker, and `upload_tests` never
sends one — what it sends is plain input/output pairs, which the problem's own
checker then judges. Look at the problem on the site afterwards and make sure it
still behaves as you expect.

**Problems whose tests need more than `.in`/`.out` pairs.** `upload_tests`
refuses a problem marked `is_manually_managed`, because its tests were set up by
hand and a preview and a backup would be incomplete. Set those on the site.

## 10. Limits, and things to know

| Limit | Value |
|---|---|
| One text result | 50 KB, cut on a character boundary and saying that it was cut |
| One upload file | 100 MB |
| One solution file | 64 KB (CLAOJ's own source limit) |
| Solutions per `check_solutions` call | 20 |
| Files per subtask | 5000 (2500 cases) |
| Unpacked data per subtask | 512 MiB |
| One subtask's archive | 128 chunks of 8 MiB |
| Confirmation code | 10 minutes, used once, for one exact request |

More things worth knowing:

- **Only reads are retried**, and one exception: a `429` from a submission, where
  nothing was created. A write that may have gone through is reported as
  *"may have gone through"* and never sent again.
- **Only the last upload of one subtask makes a test row.** The earlier ones only
  send files, so a failed one is a failure, not something that may have gone
  through.
- **Backups stay on your computer**, in `claoj-backups/` inside `CLAOJ_DIR`.
- **`save_to` never overwrites** a file, and the folder must already exist.
- **Tokens are taken out of the server's own answers**, errors and logs. It
  cannot control what your client or the chat keeps, so never paste the token into
  a conversation.
- **The confirmation codes live in memory.** Restarting the server drops them.
- **Submissions count.** Every `check_solutions` run leaves real submissions on
  the problem's statistics.

## 11. Running it from source

If you would rather build it yourself (Go 1.25+):

```bash
cd claoj-mcp
go build -trimpath -o claoj-mcp .   # and: go vet ./... && go test ./...
```

It reads the three settings from the environment and waits on `stdin`, so a client
starts it, not a person; `openapi.yaml` in this folder is the copy carried inside
the binary, from
[`docs/openapi/openapi.yaml`](../docs/openapi/openapi.yaml).

## 12. Generating tests

`generate_tests` makes a whole test folder from your programs, ready for
`upload_tests`. Put the programs and a recipe called `gen.json` in one folder:

```
claoj-work/
  sum/
    gen.json
    gen.py      # prints one input
    val.py      # optional: exits with an error on a bad input
    ok.py       # the right solution
    slow.py     # optional: a slow solution that is surely right
    hand1.in    # an input written by hand
```

```json
{
  "validator": "val.py",
  "solution": "ok.py",
  "brute": "slow.py",
  "subtasks": [
    { "points": 30, "brute": true, "tests": [
      { "file": "hand1.in" },
      { "cmd": "gen 10 {i}", "from": 1, "to": 5 } ] },
    { "points": 70, "tests": [
      { "cmd": "gen 1000000 {i}", "from": 1, "to": 10 } ] }
  ]
}
```

```python
# gen.py: the numbers after "gen" in cmd are sys.argv[1], sys.argv[2], ...
import random, sys
limit, seed = int(sys.argv[1]), int(sys.argv[2])
random.seed(seed)
print(random.randint(1, limit), random.randint(1, limit))
```

```python
# val.py
import sys
a, b = map(int, sys.stdin.read().split())
assert 1 <= a <= 10**6 and 1 <= b <= 10**6
```

```python
# ok.py
a, b = map(int, input().split())
print(a + b)
```

```python
# slow.py
a, b = map(int, input().split())
for _ in range(b):
    a += 1
print(a)
```

with `3 4` in `hand1.in`. Then say:

> *Generate the tests of the folder `sum` into `sum-tests`.*

- **The first call runs nothing.** It lists the programs and the tests and gives
  a confirmation code, which covers the contents of every file in the folder
  (not of files outside it).
  **The programs then run on your computer with your own access**, so confirm
  only programs you trust.
- For every test: the input is made or read, the validator checks it, and the
  solution's output becomes the answer (a solution that prints nothing is an
  error). In a subtask with `"brute": true` the
  slow solution must agree, compared word by word, or with your testlib
  `"checker"` (C++) when there is one.
- `cmd` starts with the name of a program in the folder: `gen` is `gen.cpp` or
  `gen.py`. You can have several, with any names. `{i}` counts from `from` to `to`.
- `"time_limit_seconds"` (default 10, at most 60) is how long one program may run.
- If anything fails, no folder is made. The message names the test, and its
  input is kept in `<out>.failed.in`.
- One call makes at most 2000 tests and 1 GiB.

**What has to be installed.** Python programs need Python 3. C++ programs need
`g++` or `clang++`: on Windows install MSYS2 or WinLibs, on macOS run
`xcode-select --install`. If the compiler is somewhere unusual, set `CLAOJ_CXX`
to its full path in the client's `env` block. C++ that includes `testlib.h` needs
that file in the same folder.

## 13. Importing from Polygon

1. On Polygon open the problem → **Packages** → create one and wait until it is
   ready. Take the **full** package (offered as *Windows* or *Linux*), not the
   *Standard* one: a full package holds every test file, so nothing has to run.
2. Put the zip in `CLAOJ_DIR` and say:

   > *Import the Polygon package `sum-7.zip` into the folder `sum` as problem SUM.*

3. You get a folder with `tests/` (ready for `upload_tests`), `package/` (the
   unpacked zip) and `next-steps.md`: the exact calls that create a **hidden**
   problem, set its checker, upload the tests and check its solutions. The import
   itself sends nothing to CLAOJ.

Before you upload, choose the languages the problem accepts (the first two calls
in `next-steps.md`): CLAOJ refuses every submission to a problem without any.

With a standard package the missing files are made with the package's own
generators and main solution, after a confirmation code, as in section 12. **Those
programs were written by whoever made the package.**

What to know:

- An all-or-nothing group (`complete-group`) becomes one subtask; a group with
  points for each test becomes one subtask per test; a problem without points
  becomes one subtask of 100.
- Tests worth 0 points, usually the samples, are left out, and the answer says which.
- **Dependencies between groups are not carried over.** CLAOJ's API cannot set
  them, so every subtask is judged on its own.
- Points must be whole numbers. Nothing is rounded: the import stops.
- The assistant converts the LaTeX statement. Read it before you publish.
- Interactive problems, problems that use input or output files, and tests one
  script line makes several of, need the full package.
- Solutions tagged with more than one possible verdict, and languages other than
  C++ and Python 3, are listed for you to check by hand.
