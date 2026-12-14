# 52. The Homebrew cask installs the man pages and shell completions

## Status

Accepted

## Status of ADR-0044

This corrects ADR-0044's out-of-scope note on Homebrew. ADR-0044's
decision, a man page generated at release time and bundled into the
release archive, is unchanged.

## Context

#190: nothing installs xlq's man pages. `cmd/gendoc` generates
`xlq.1` and `xlq-sheets.1`, and `.goreleaser.yaml` puts them at the
root of each release archive, but a Homebrew user who runs `man xlq`
gets no manual entry. ADR-0051 left a `man xlq` pointer out of the
`--help` footer for this reason.

ADR-0044 left Homebrew out of scope because "`homebrew_casks` has no
Formula-style `man1.install` stanza - casks don't manage `MANPATH`",
and making it work would mean reopening ADR-0016's formula-vs-cask
choice or adding another `postflight` hook. That's wrong:

- **Homebrew casks have a `manpage` stanza.**
  `Library/Homebrew/cask/artifact/manpage.rb` symlinks the page into
  Homebrew's `share/man/man<section>`, which is on `man`'s search path
  for a Homebrew install.
- **GoReleaser writes the stanza.** The `homebrew_casks` schema
  (GoReleaser v2.20.6, `goreleaser jsonschema`) has a `manpages`
  field, a list of paths inside the archive.

The same applies to shell completions. Casks have `bash_completion`,
`zsh_completion` and `fish_completion` stanzas, and GoReleaser's
`completions` field (with `bash`, `zsh` and `fish` keys) writes them.
Today the reference page tells users to run `xlq completion <shell>`
and copy the output somewhere themselves.

A local `goreleaser release --snapshot` with both fields set wrote
this into the cask:

```ruby
binary "xlq"
manpage "xlq-sheets.1"
manpage "xlq.1"
bash_completion "completions/xlq.bash"
zsh_completion "completions/_xlq"
fish_completion "completions/xlq.fish"
```

These are declarative stanzas, not hooks, so they don't touch the
`postflight_steps` surface that broke in ADR-0028.

## Decision

1. **The cask installs both man pages**, via `manpages` in
   `homebrew_casks`. They're already in the archive.
2. **The cask installs bash, zsh and fish completions**, via
   `completions` in `homebrew_casks`. A `before.hooks` step runs
   `xlq completion <shell>` for each shell into `completions/`, and
   `archives.files` adds each of the three scripts to the archive
   under `completions/`, one entry per file, matching the man pages.
   Zsh's file is named `_xlq`, the name zsh's completion system looks
   up, so archive
   users can drop it straight into a directory on their `fpath`
   (Homebrew would rename it to that anyway). PowerShell is left out:
   Homebrew has a `pwsh_completion` stanza, but GoReleaser's
   `completions` field has no key for it.
3. **The reference page's "Man page" and "Shell completions"
   sections** say that Homebrew installs them, and keep the manual
   steps for archive users.
4. **The `--help` footer gains a `man xlq` pointer** only after a
   real release confirms that `brew install` links the pages. A
   snapshot proves what the cask file says, not what Homebrew does
   with it.

## Consequences

- `.goreleaser.yaml`: one `before.hooks` entry, three `archives.files`
  entries (one per completion script), and `manpages`/`completions`
  on the cask.
- Every release archive gains a `completions/` directory, so archive
  users get the scripts too, not just Homebrew users.
- Completions are generated from the release build's own command
  tree, like the man pages, so they match that version's flags.
- `go install` builds and installs the `xlq` binary from source, but
  not the man pages or completions: those exist only in the release
  archive.
- If a stanza's path doesn't exist in the archive, `brew install`
  fails for everyone (Homebrew raises a `CaskError` for a missing
  source). The snapshot check above confirms the paths
  match, and the first real release is the final check.
