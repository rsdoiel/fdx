# Changes

Reconstructed for v1.0.3 and v1.0.4 from the tags and the git history; maintained going forward.

## v1.0.7 — 2026-12-23

Several of these change what the programs write.

### Fixed

- `FromFountain` no longer writes the blank lines between elements as `Empty` paragraphs, a type Final Draft does not have (issue #4, pull request #5, from Dimitris Apostolou).
- `FromFountain` removes Fountain's forcing markers from the text. Lyrics are `Singing` paragraphs, and centered `> text <` is an `Action` paragraph aligned to the center.
- The title page is written as plain text with Fountain keys: the first paragraph as `Title:` and the rest under `Notes:`. It was bare text, which reads back as action. `FromFountain` keeps `Notes:`.
- The plain text form adds `.`, `!` or `>` where a heading, action or transition would otherwise be read as something else, and puts a blank line before a character, transition or heading.

### Changed

- Requires fountain v1.0.6, which reads the title page, scene headings and dialogue differently; see its change log.
- Go 1.27.5 is the minimum version (was 1.27.4).

## v1.0.6 — 2026-11-28

### Changed

- **The documentation website is published for the Markdown web**, as opml, cmarkfind and cmarkbrowser are. `website.mak` lists the
  pages by name (`PAGE_ORDER`) and builds an HTML page beside each Markdown page with a `<link rel="alternate"
  type="text/markdown">` to its Markdown, `index.md` (a copy of `README.md`, the page a BonBon browser asks for) and
  `/.well-known/toc.opml`, written by the new `toc.bash`; `.nojekyll` keeps GitHub Pages from hiding it. The manual pages and
  the install notes start with YAML front matter so each has a distinct title in the table of contents, and the help text of
  the two programs starts with the same YAML (it started with a pandoc `%` title block that a CommonMark reader shows as
  text); `-help` output changes accordingly. `links-to-html.lua` rewrites only links to the site's own pages. Links inside the
  Markdown pages are `.md` links (`user-manual.md` linked to `.html` pages; `testdata.md` linked to `fountain.io` as a relative
  path). `site_test.go` keeps it so.
- Go 1.27.4 is the minimum version (was 1.27.3): the release is built with 1.27.4, and `check-go-version` requires the minimum to be the highest Go the release is built with.
- **A paragraph's text runs make one line** (pull request #3, Dimitris Apostolou). Final Draft starts a new `<Text>` run wherever
  the style changes, and some files carry one run per word. `Paragraph.String` wrote each run on its own line, so a character
  `<Text>The </Text><Text>Narrator</Text><Text> (V.O.)</Text>` became `THE \nNARRATOR\n (V.O.)` and Fountain no longer read a
  character (scripttool issue 3); action and dialogue broke up the same way. The runs are now joined first and the Type's rules
  (upper case, the `#NUMBER#` after a heading, parentheses, `~`, `> <`) are applied to the line once. A one-run paragraph renders
  as before. On a 333-paragraph file with one run per word, `fdx2txt` output now reads back with the source's characters and
  dialogue. New tests in `string_test.go`.
- `release.bash` and `release.ps1` resume an interrupted draft release (workspace DR-0013, proposed): run the script again and it
  uploads only the files the draft does not already hold, replacing one whose SHA-256 differs. A published release, or a draft
  for another commit, still stops it. `release.ps1` also takes the DR-0012 flow (no "prep" commit or push, a committed-and-pushed
  check, `--target HEAD`, `-DryRun`). `release_test.go` drives `release.bash` with a stand-in `gh`. `release.ps1` has not been run:
  there is no PowerShell on harvey.

## v1.0.5 — 2026-11-18

### Changed

- **The licence is the GNU Affero General Public License, version 3 or (at your option) any later version, throughout.**
  `LICENSE` has said so since v1.0.3 (2024-05-20), but the headers of `fdx.go`, `fromfountain.go` and `fdx_test.go` still
  carried the BSD 2-Clause text of v1.0.2 and earlier, and no release note recorded the change. The headers now carry the AGPL
  notice, and `LicenseText` (shown by `-license`) is the AGPL text. v1.0.2 and the releases before it remain available under the
  BSD 2-Clause licence they were published with.
- **The two programs follow the workspace command line conventions.** Exit codes follow workspace DR-0003: 2 for a bad command
  line (an unknown option, a bad value, a surplus argument), 65 for input that is not an fdx file, 66 for a missing input,
  73 for an output that cannot be created, 74 for a read or write failure, 77 for a permission refusal. Before, every
  failure exited 1. An error is one line on standard error prefixed with the program name; `-quiet` drops the message and keeps
  the code. A script that tested for exit status 1 must test for non-zero.
- `-h`, `-l` and `-v` join `-help`, `-license` and `-version`; `-input`, `-output` and `-nl` are long and short spellings of
  `-i`, `-o` and `-newline`. The input and output may be given as the first and second argument; a third argument is an error
  (before, any argument was ignored and the program read standard input). `-help`, `-license` and `-version` answer before any
  file is opened. The trailing newline defaults are unchanged: `fdx2txt` adds none, `txt2fdx` adds one.
- A run that fails no longer creates or empties the output file; it is created after the input has been read and converted.
- Help text is Markdown in the man page structure with an EXIT STATUS section, kept in `internal/cli/helptext.go`; the command
  code moved to `internal/cli`. The `*.1.md` pages are generated from it by `make`.
- Every exported type, function and constant in the package has a documentation block with an example. The deprecated `io/ioutil`
  calls are gone. Dead commented-out code in `fdx.go` was removed.
- Tests: package coverage 54% to 99%, `internal/cli` 0% to 94% (run in process as well as through the built binaries). They pin what the
  code plainly intends (styles, paragraph rules, title page fields, nil handling, exit codes); they do not claim Final Draft agrees.
- Requires fountain v1.0.4. Go 1.27.3 is the minimum version. The Makefile gained `check-go-version` and `check-committed`; a
  release is built from a clean, pushed commit (workspace DR-0012); `release.bash` takes `--dry-run`; the armv7l target and the
  website's pagefind search are gone.

The package API is unchanged from v1.0.4.

## v1.0.4 — 2026-10-20

- Scene numbers survive a Fountain to FDX round trip. A Fountain heading ending `#12A#` becomes a Scene Heading with the FDX
  `Number` attribute set to `12A` and the text without the marker; a `Number` on a Scene Heading is written back to Fountain as
  `#12A#`. Requires fountain v1.0.3.

## v1.0.3 — 2024-05-20

- Changed the licence from BSD 2-Clause to AGPL-3.0-or-later (`LICENSE`).
