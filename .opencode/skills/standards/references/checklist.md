# Google Go Style — Condensed Checklist

Distilled from the Google Go Style Guide (normative core):
- Guide: https://google.github.io/styleguide/go/guide
- Decisions: https://google.github.io/styleguide/go/decisions
- Best practices: https://google.github.io/styleguide/go/best-practices

Severity: items under **Core** are "Must fix"; items under **Decisions** and
**Best practices** are "Consider".

## Style principles (order of importance)

1. Clarity — purpose and rationale clear to the reader
2. Simplicity — simplest way to accomplish the goal
3. Concision — high signal-to-noise ratio
4. Maintainability
5. Consistency — with the package first, then the broader codebase

## Core: Formatting

- All source must match `gofmt` output; use `goimports` for imports.
- No fixed line length. If a line feels too long, refactor rather than split.
- Never split a line before an indentation change (function/conditional
  declaration) or to wrap a long string literal (URLs).

## Core: Naming

- MixedCaps (or mixedCaps); no underscores in Go identifiers (exceptions:
  test function names like `TestFoo_Bar`, generated code, syscall-style libs).
- Filenames may use underscores; they are not identifiers.
- Initialisms keep uniform case: `ID`, `URL`, `XMLAPI`, `xmlAPI` — never
  `Id`, `Url`, `XmlApi`.
- No stutter between package and symbol: `widget.New` not
  `widget.NewWidget`; `db.Load` not `db.LoadFromDatabase`.
- Getters have no `Get` prefix: `Counts()` not `GetCounts()`. Use `Fetch`/
  `Compute` when the call is expensive or can block/fail.
- Receiver names: 1–2 letters, abbreviation of the type, consistent for the
  type; never `this`/`self`; omit the name if unused.
- Variable name length ∝ scope size. Small scope: `c`, `i`; large scope:
  multi-word names. Familiar short names: `r` (Reader/Request), `w` (Writer).
- Omit type words from names: `users` not `userSlice`, `count` not `numUsers`.
- Omit context already given by package/type/function name.
- Constants use MixedCaps like everything else — no `MAX_SIZE`, no `kFoo`.
  Name constants for their role, not their value (`MaxPacketSize`, not `Twelve`).

## Core: Comments

- Every top-level exported name has a doc comment; also comment non-obvious
  unexported types/functions.
- Doc comments are full sentences beginning with the name and ending in a
  period: `// Request represents a request to run a command.`
- Exactly one package comment per package, adjacent to `package` with no
  blank line. For `package main`, start with the binary name:
  `// Command seedgen ...`. Long package docs may live in `doc.go`.
- Wrap long comments (~80–100 cols), consistently within a file.

## Core: Imports

- Group in order: stdlib; third-party/project; (protos); blank side-effect
  imports — separated by blank lines.
- Don't rename imports unless required (collision) or it clearly helps
  (e.g. `util`, `v1`). Keep renames consistent across files.
- No `import .` (dot imports).
- Blank imports (`import _ "..."`) only in `main` packages or tests.

## Core: Errors

- Use `error` to signal failure; `error` is the last result parameter.
- Return the `error` interface type, not concrete error types (`*os.PathError`)
  — typed-nil-in-interface bugs.
- Error strings: not capitalized (unless proper nouns/exported names), no
  trailing punctuation. Logging is exempt (capitalize log messages).
- Handle every error: handle, return, or (rarely) log.Fatal/panic. Discarding
  with `_` requires a comment explaining why it is safe.
- No in-band errors (-1, "", nil to mean failure); return `(value, ok)` or
  `(value, error)`.
- Indent the error flow: check error, return/continue, then normal code at
  base indentation. No `else` block after a terminating `if`.
- Don't use `panic` for normal error handling.
- A function taking `context.Context` should usually return an `error`.

## Core: Functions & language

- Prefer explicit returns; naked returns only in tiny functions.
- Don't name result parameters just to avoid declaring a variable; name them
  when multiple same-type results or deferred mutation require it.
- Avoid unnecessary repetition of near-identical code; factor it out
  (table-driven tests are the canonical example).
- Avoid unnecessary abstraction; simplicity beats speculative generality.

## Decisions: Naming details

- Package names: lowercase letters/digits only, no underscores, unbroken
  multi-word (`tabwriter`). Avoid names likely shadowed by common variables
  (`count`); avoid `util`, `common`, `helper`, `model`, `testhelper`.
- Prefer noun-first names; drop words that repeat surrounding context
  (`Report` in package `reporting`, not `ReportingReport`).
- Single-letter names only when the full word is obvious and repetition would
  be noise.

## Decisions: Literals

- Use composite literals rather than field-by-field assignment.
- Always use field names for structs from other packages; optional (but often
  clearer) for local types.
- Matching braces: closing brace at the same indentation as the opener.
- Omit repeated type names in slice/map literals: `[]*T{{A: 1}, {A: 2}}`.
- Omit zero-value fields from struct literals when nothing is lost.
- `gofmt -s` removes some redundant literal syntax.

## Decisions: Slices & nil

- Prefer nil slices: `var t []string` over `t := []string{}`.
- Don't make APIs distinguish nil vs empty slices; check with `len(s) == 0`.
- Exception: JSON encoding — `nil` encodes to `null`, `[]string{}` to `[]`.

## Decisions: Context

- `context.Context` is the first parameter of any function doing I/O,
  blocking work, or calling remote services: `func Do(ctx context.Context, ...)`.
- Don't store contexts in structs unless the struct's lifetime is bound to it.
- Don't pass nil contexts; pass `context.Background()` or `context.TODO()`.

## Best practices: Testing

- Table-driven tests: one slice of `struct{ name, input, want..., wantErr }`,
  loop with `t.Run(tt.name, ...)`.
- Name test functions `TestX`, `TestX_case`; subtests via `t.Run`.
- Call `t.Parallel()` in parallel tests/subtests.
- Use `t.Errorf`/`t.Fatalf` over `t.Log`; identify the function under test in
  failure messages: `t.Errorf("Parse(%q) = %v, want %v", in, got, want)`.
- Use `cmp.Diff` (or reflect.DeepEqual for simple types) for comparisons.
- Clean up with `t.Cleanup`; don't `os.Exit` or `panic` in tests.
- Black-box tests use `package foo_test` in `_test.go` files.
- Runnable doc examples belong in test files (`func ExampleFoo()`).

## Best practices: API design

- Minimize the exported surface: "if in doubt, leave it out."
- Accept interfaces, return concrete types.
- Prefer small interfaces (io.Reader pattern) defined by the consumer.
- Zero-value construction is a feature: design structs usable at their zero
  value.
- Don't use package-level mutable state; prefer explicit dependencies.
- Use functional options or an options struct once a constructor has more
  than ~3 parameters.
