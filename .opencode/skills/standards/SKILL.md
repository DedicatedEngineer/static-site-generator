---
name: standards
description: Review Go code against the Google Go Style Guide (naming, formatting, comments, errors, imports, testing). Use when asked to check, lint, review, or audit Go code for style or standards compliance.
---

## Workflow

1. Determine scope: the paths or files named by the user; default to the whole
   project (`go list -f '{{.Dir}}' ./...` or all `*.go` files).

2. Run the mechanical checks first and record their output:
   - `gofmt -l .` — any listed file is a formatting violation
   - `goimports -l .` (if installed) — import grouping/violations
   - `go vet ./...` — correctness issues
   - `go build ./...` — must compile; report failures and stop if broken

3. Read `references/checklist.md` (condensed rules from the Google Go Style
   Guide at https://google.github.io/styleguide/go/guide).

4. Read each Go file in scope and review it against the checklist. Focus on:
   - Naming (packages, receivers, initialisms, stutter, Get prefixes)
   - Doc comments on exported names
   - Error handling style (last return value, string style, early return)
   - Import grouping and renaming
   - Composite literals, nil slices, named results, naked returns
   - Test conventions (table-driven, `t.Parallel`, naming)

5. Report findings as a Markdown table:

   | Location | Severity | Rule | Suggested fix |
   |---|---|---|---|
   | path/file.go:42 | Must fix | Error strings lowercase | `fmt.Errorf("Something")` → `fmt.Errorf("something")` |

   Severity mapping: **Must fix** = Core guidelines section of the checklist;
   **Consider** = Style decisions section. Omit files with no findings and
   state clearly which files passed.

6. Do not edit any files unless the user explicitly asks for fixes. When asked
   to fix, apply the smallest change that satisfies the rule, then re-run the
   mechanical checks to confirm.

## Notes

- Consistency within a package beats abstract rule-lawyering; if the codebase
  already consistently deviates from a "Consider"-level rule, note it once
  rather than flagging every occurrence.
- Generated files (e.g. `*.pb.go`, files with `Code generated ... DO NOT EDIT`)
  are exempt from all checks.
- If `gofmt` alone accounts for a finding, recommend running the tool instead
  of hand-editing.
