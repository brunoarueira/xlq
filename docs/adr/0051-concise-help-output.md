# 51. Concise `--help`: one docs link, no ADR links

## Status

Accepted

## Status of ADR-0044

This supersedes part 1 of ADR-0044 (every `--help` explanation and
flag description leads with a docs-site link and keeps an ADR link
after it). Part 2 of ADR-0044, the generated man page bundled into
the release archive, is unchanged.

## Context

#187: `xlq --help` has grown to a wall of text. The long description
is six paragraphs, and the `--csv`, `--tsv`, `--ndjson`, `-i`,
`--timeout`, `--max-size` and `--config` descriptions each carry two
full URLs, so each of those flag lines runs past 250 columns. Finding
which flag does what means reading past the links.

The cause is ADR-0044's rule that every explanation keeps an ADR link
next to its docs-site link. The ADR link was there to be a
version-safe reference: an accepted ADR never changes, while the docs
site tracks the latest release. Two existing tests in
`internal/cli/filter_test.go` enforce that rule
(`TestHelpNeverReferencesABareLocalDocsPath` and
`TestHelpPairsEachDocsLinkWithAnADRFallback`).

Comparable CLIs, checked against their current `--help` output:

- **jq** (62 lines): one sentence, one example, one line per flag,
  and a footer pointing at `man jq` and the docs site. No URLs in
  flag descriptions.
- **yq** (cobra, like xlq): one docs link at the top, examples with a
  `#` comment each, one-line flag descriptions.
- **gh**: grouped commands, a few examples, and a `LEARN MORE` footer
  with the manual URL and `gh help <topic>` for longer material.
- **kubectl**: moves global flags out of `--help` entirely, behind
  `kubectl options`.
- **ripgrep** and **fd**: two levels, short `-h` and long `--help`.

None of them links design rationale from `--help`, and none puts a
URL inside a flag description.

The version-safety ADR-0044 was protecting is weaker than it looks:

- ADR-0044's own Context calls the risk of the docs site drifting
  from an old binary "narrow and mostly cosmetic", and ADR-0037's
  semver policy already requires a version bump for anything that
  would contradict the existing docs.
- `docs/reference.md` already says it reflects the latest release
  and tells the reader how to check their own version.
- An ADR records a decision for someone reviewing the design. ADR-0044
  itself says it "was never written to explain a flag to someone who
  just typed `--help`".
- Release-archive users already get a man page generated from their
  exact build (ADR-0044 part 2).
- Each reference-page section linked from `--help` already links
  to its ADR, so the rationale stays one click away from the docs link.

## Decision

1. **`--help` contains no ADR links.** `adrURL` is removed from
   `internal/cli`.
2. **`--help` contains exactly one docs-site link**, in a footer
   after cobra's usage text. No flag description and no part of the
   long description has a URL. The footer has no `man xlq` pointer
   yet: the man page ships only inside the release archive, and
   neither Homebrew nor `go install` installs it, so the pointer
   would fail for most users. #190 covers installing it through the
   Homebrew cask, after which the pointer can be added.
3. **The long description is one or two sentences**: what xlq does
   and which file formats it reads. What the long description
   explains today (multiple files, `-i`, the config file,
   `--input-format`/`--delimiter`) moves into the examples.
4. **Each example has a trailing `# comment`** saying what it does,
   as yq does. The list stays short, one example per feature, not one
   per flag.
5. **Each flag description is one short clause**, still with its
   default. Detail that doesn't fit, such as what `--max-size` covers
   for xlsx or how `--csv` flattens a result, belongs in the
   reference page section for that flag.
6. **`docs/reference.md` must cover everything removed from
   `--help`.** It keeps its ADR links, so it is where the design
   rationale is reached from.
7. **Tests guard the new shape** instead of ADR-0044's pairing rule:
   `--help` contains no `adrURL`, `docs/adr` or `ADR-` text,
   contains `docsURL` exactly once, and has no line longer than 100
   columns, so a URL creeping back into a flag description fails CI.

### Alternatives considered

- **Short `-h`, long `--help` (ripgrep, fd).** Cobra has a single
  help flag, so this needs a custom flag and template for a split
  xlq doesn't need once the links are gone.
- **`xlq help <topic>` subcommands (gh).** This would duplicate
  reference page content inside the binary and add a second copy to
  keep in sync.
- **A version-pinned link to `docs/reference.md` at the release
  tag.** This would restore version safety without ADR links, but
  development builds report version `dev` and have no tag, and the
  link would land on GitHub's rendered markdown instead of the docs
  site.
- **Grouping flags (Output / Input / Editing / Limits).** Cobra only
  groups commands, not flags, so this needs a custom usage template.
  It is independent of this decision and can follow separately.

## Consequences

- `internal/cli/root.go`: `Long`, `Example` and every flag
  description are rewritten. `adrURL` and its doc comment go away.
- `internal/cli/filter_test.go`: the two ADR-0044 tests are replaced
  by the checks in decision 7.
- The generated man page (`cmd/gendoc`) is built from the same
  strings, so it gets shorter too. It is a reference for the flags,
  not a replacement for the reference page.
- Someone on an old binary installed through Homebrew or `go install`
  has no man page (ADR-0044's known gaps) and now no ADR link either.
  For them, the docs site is the only reference, and its "latest
  release" note is what warns them about a mismatch. Given semver
  (ADR-0037), this is accepted.
- The change lands as three PRs into a `feature/concise-help` branch:
  this ADR, then the reference page (so it covers everything before
  `--help` drops it), then the CLI text and tests. One PR merges the
  feature branch into `main`.
