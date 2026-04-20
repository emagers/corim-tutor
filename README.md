# corim-tutor

An interactive, hands-on Go CLI that teaches **CoRIM**
([draft-ietf-rats-corim](https://datatracker.ietf.org/doc/draft-ietf-rats-corim/))
through 13 bite-sized lessons. Each lesson pairs a plain-English concept
explanation with a small exercise that you solve by editing JSON files on
disk — the tool then validates your work using the real
[`github.com/veraison/corim`](https://github.com/veraison/corim) library,
so the artifacts you build are interoperable with `cocli` and Veraison.

The two signing lessons (`11-cose-sign` and `capstone`) generate **real
signed COSE_Sign1 CBOR** using ES256, verify the round-trip, and leave
the `.cbor` + public-key PEM on disk so you can poke at them with other
tools.

---

## Requirements

- Go 1.21+ (`go version`)
- Windows, macOS, or Linux. All examples below use PowerShell; on
  macOS/Linux use `./corim-tutor` instead of `.\corim-tutor.exe`.

## Build

From the repo root:

```powershell
# Fetch deps and build the binary in the current directory.
go mod tidy
go build -o corim-tutor.exe .
```

Produces `corim-tutor.exe` (≈ 18 MB, statically linked). There are no
runtime dependencies.

Optional — install it onto your `PATH`:

```powershell
go install .
# binary lands in $(go env GOPATH)\bin\corim-tutor.exe
```

## Quick start (TL;DR)

```powershell
.\corim-tutor.exe                 # auto-scaffolds lesson 01, prints the concept
# ...edit work\01-rats\questions.json...
.\corim-tutor.exe check 01-rats   # validate; on success, run the CLI again for the next lesson
```

Progress is persisted to `%USERPROFILE%\.corim-tutor\progress.json`
(`~/.corim-tutor/progress.json` on Unix).

---

## Commands

Every example below assumes you are in the repo root and have already
built `corim-tutor.exe`.

### `corim-tutor` (no args) — jump to the next lesson

Equivalent to `show` for the first uncompleted lesson. If you are
starting fresh, this scaffolds `work\01-rats\` and prints the concept.

```powershell
.\corim-tutor.exe
```

### `list` — show the full curriculum with your progress

```powershell
.\corim-tutor.exe list
```

```
CoRIM Tutor — Lessons
─────────────────────────────────────────────────────────────
· 01-rats                    RATS — roles & artifacts (the big picture)
· 02-cbor-cose               CBOR & COSE — the wire format under CoRIM
· 03-comid-skeleton          CoMID — the minimum viable document
· 04-class-instance          Environment — class, instance, and group
· 05-reference-triple        Reference triples — the golden values
...
Done: 0 / 13
Start with:  corim-tutor show 01-rats
```

Completed lessons are marked with a `✓`.

### `show <id>` — display a lesson and scaffold its workspace

Prints the CONCEPT + EXERCISE, and creates `work\<id>\` with starter
files if they don't already exist. Safe to run repeatedly — it will
*never* overwrite files you've edited (use `scaffold --force` for that).

```powershell
.\corim-tutor.exe show 05-reference-triple
```

Output ends with a `YOUR WORKSPACE` section listing the files that were
created, and a `NEXT` section with the exact `check` command to run.

### `scaffold <id>` — (re)generate starter files

`show` already does this implicitly, but you can call it directly if you
just want the files without the concept text, or to reset a lesson's
files back to the template:

```powershell
.\corim-tutor.exe scaffold 05-reference-triple                # no-op if files exist
.\corim-tutor.exe scaffold 05-reference-triple --force        # overwrite existing
.\corim-tutor.exe scaffold 05-reference-triple --out mywork   # custom directory
```

### `check [<id>] [<dir>]` — validate your answers

The path is optional and defaults to `work\<id>`. If you run `check`
with no arguments at all, it validates whichever lesson is next.

```powershell
.\corim-tutor.exe check                           # auto-pick next lesson in ./work
.\corim-tutor.exe check 01-rats                   # validate work\01-rats\
.\corim-tutor.exe check 05-reference-triple mywork  # custom directory
```

Example of a passing run:

```
✓ 01-rats passed
  ✓ q1: Which RATS role produces Evidence?                        answer=attester
  ✓ q2: Which RATS role consumes an Attestation Result to make...  answer=relying-party
  ✓ q3: A CoRIM is a transport for supplier-supplied data that...  answer=reference-values-and-endorsements
  ...
Marked 01-rats complete.
```

Example of a failure — the offending line is pointed out so you can fix
it without re-reading the whole concept:

```
✗ 01-rats failed
  ✗ q3: A CoRIM is a transport for supplier-supplied data that ...
      expected=reference-values-and-endorsements  got=evidence
```

### `next` — print what's next without doing anything

```powershell
.\corim-tutor.exe next
```

Useful for scripting or when you just want a reminder.

### `progress` — summary of completed lessons

```powershell
.\corim-tutor.exe progress
```

```
Progress: 3 / 13 complete
  ✓ 01-rats        (2026-04-17 13:30:04)
  ✓ 02-cbor-cose   (2026-04-17 13:31:22)
  ✓ 03-comid-skeleton (2026-04-17 13:33:47)
```

### `reset <id>` / `reset --all` — re-do a lesson

Clears the "complete" flag and deletes the lesson's `work\<id>\`
directory so you can start fresh. `--all` wipes everything including
`%USERPROFILE%\.corim-tutor\progress.json`.

```powershell
.\corim-tutor.exe reset 01-rats
.\corim-tutor.exe reset --all
```

### `tooling` — external CoRIM tooling reference

Static cheat sheet of the ecosystem the tutor does **not** replace:
`cocli`, `corim-tool` (Rust), `gen-corim`, Veraison services, plus
VSCode `json.schemas` configuration tips and a paste-ready GitHub
Actions workflow that signs a CoRIM on release.

```powershell
.\corim-tutor.exe tooling
```

---

## Curriculum

| ID                          | Topic                                                          |
|-----------------------------|----------------------------------------------------------------|
| `01-rats`                   | RATS roles; Evidence vs Reference Values vs Endorsements (quiz)|
| `02-cbor-cose`              | CBOR tags 500–508 and COSE_Sign1 structure (quiz)              |
| `03-comid-skeleton`         | Minimum viable CoMID (tag-identity, entities, triples)         |
| `04-class-instance`         | Environment — class / instance / group                         |
| `05-reference-triple`       | reference-triples — the golden values                          |
| `06-endorsement-triple`     | endorsed-triples — min-svn, flags                              |
| `07-attest-key-triple`      | attester-verification-keys — binding key to environment        |
| `08-dev-identity-triple`    | dev-identity-keys — IDevID-style claims                        |
| `09-coswid`                 | CoSWID alongside CoMID inside a CoRIM                          |
| `10-corim-wrapper`          | Wrapping CoMIDs in an unsigned CoRIM (id / profile / validity) |
| `11-cose-sign`              | Signing with ES256 → COSE_Sign1, then verifying round-trip     |
| `12-profiles`               | The profile mechanism; why Verifiers reject unknown ones (quiz)|
| `capstone`                  | Build a full signed CoRIM for a fictional device               |

After `11-cose-sign` or `capstone` passes, inspect the CBOR it produced:

```powershell
go install github.com/veraison/corim/cocli@latest
cocli corim display --file work\capstone\signed-corim.cbor
```

---

## Existing CoRIM tooling (summary)

Run `corim-tutor tooling` for the full reference including VSCode and
GitHub Actions snippets. Highlights:

- **[cocli](https://github.com/veraison/corim/tree/main/cocli)** — official Veraison Go CLI: create / sign / verify / display.
- **[corim-tool](https://github.com/arm-software/corim-tool)** — Rust equivalent.
- **[gen-corim](https://github.com/veraison/gen-corim)** — Go CLI that derives endorsement CoRIMs from PSA/CCA evidence.
- **[veraison/corim](https://github.com/veraison/corim)**, **[veraison/swid](https://github.com/veraison/swid)**, **[veraison/go-cose](https://github.com/veraison/go-cose)** — the Go libraries this tutor builds on.
- **[Veraison services](https://github.com/veraison/services)** — the reference verifier that consumes CoRIMs.
- **VSCode** — no dedicated extension; pair the veraison JSON schemas
  with `json.schemas` in `settings.json` and invoke `cocli` from
  `tasks.json`. The `tooling` command prints a ready-made snippet.
- **CI/CD** — `cocli` slots cleanly into GitHub Actions; see
  `corim-tutor tooling` for a paste-ready workflow that creates and
  signs a CoRIM on tag push.

---

## Troubleshooting

- **Box-drawing characters look garbled on Windows.** Run `chcp 65001`
  once per PowerShell session to switch the console to UTF-8.
- **`check` says "missing answer for qN".** You left a `"?"` in the
  `answer` field. Replace it with a real value.
- **`check` for signing lessons fails with a COSE error.** Delete
  `work\<id>\` and rerun `show <id>` — the scaffold regenerates the
  ES256 key material.
- **Want to start over completely?** `corim-tutor reset --all`.

## Layout

```
corim-tutor/
├── main.go              CLI dispatch + scaffold/check/show
├── lesson.go            Lesson type + registry
├── lessons_quiz.go      01-rats, 02-cbor-cose, 12-profiles
├── lessons_comid.go     03..08 CoMID-centric lessons
├── lessons_corim.go     09 CoSWID, 10 wrapper, 11 sign, capstone
├── helpers.go           JSON utilities + quiz framework
├── progress.go          Progress persistence
├── tooling.go           `tooling` command content
├── docs/                Companion reference docs (one per lesson)
│   ├── 01-rats.md       …
│   ├── 02-cbor-cose.md  CBOR / COSE tag & label tables
│   ├── 04-class-instance.md  worked examples of every environment shape
│   └── …
└── README.md            this file
```
