# Onboarding guide

## Overview
A guide for newcomers that explains every line of the module. `build.py` joins the real source, the notes and the page parts into one self-contained `index.html`.

## Interface
- `python3 docs/onboarding/build.py`: rebuilds `index.html`; takes no arguments. `[build.py:G]`
- Notes format: `@ <path>` starts a file, then one `<first>-<last> | <title> | <text>` line per block, with optional `||go` and `||why` asides. `[build.py:notes]`
- Page templates may embed source with `{{snip <path> <first> <last>}}`. `[build.py:snippet]`
- `evaluate(i, cfg)`: the rules of `status.go` in JavaScript, for the playground. `[rules.js:evaluate]`
- `LESSONS` and `PAGES`: the reading route and the pages. `[app.js:LESSONS]` `[app.js:PAGES]`

## Invariants
- Never edit `index.html` by hand: every build overwrites it. `[build.py:t]`
- Every file that git tracks outside `docs/` needs notes, except `README.md`, `LICENSE` and the `CLAUDE.md` files; otherwise the build stops. `[build.py:missing]`
- The notes of a file must cover all its lines in order, without gaps. `[build.py:files]`
- The embedded code must equal the source exactly; the build asserts it. `[build.py:code]`
- The build does not check that the line numbers in `{{snip}}` and in the code links of `app.js` still point at the right code: check them when code moves. `[build.py:snippet]` `[app.js:LESSONS]`
- A new source file also needs a place in `LESSONS`; the build does not check that. `[app.js:LESSONS]`
- `rules.js` mirrors `Product.Evaluate` by hand: change it together with `status.go`. No check in this repository compares the two. `[rules.js:evaluate]`
- A build that passes proves the notes are complete, not that they are true: reread the notes and pages near a change. `[build.py:notes]`
- `compat_test.go` must keep a `v010Licence` constant: the guide's sample licence is read from it, and the first lab holds the matching public key. `[build.py:lic]` `[app.js:PUB]`

## Side Effects
- Building runs `git ls-files`, reads the module's source and writes `index.html`. `[build.py:tracked]` `[build.py:t]`
- The page saves the reader's state in the browser's `localStorage` under `golic.*`. `[app.js:store]`

## Verification
- Run: `python3 docs/onboarding/build.py`, then open `index.html` and check that the browser console shows no errors. CI does not run this.
