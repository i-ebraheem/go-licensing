# Onboarding guide

## Overview
A guide for newcomers that explains every line of the module. `build.py` joins the real source, the notes and the page parts into one self-contained `index.html`.

## Interface
- `python3 docs/onboarding/build.py`: rebuilds `index.html`; takes no arguments. `[build.py:G]`
- Notes format: `@ <path>` starts a file, then one `<first>-<last> | <title> | <text>` line per block, with optional `||go` and `||why` asides. `[build.py:notes]`
- In `template.html`, `{{snip <path> <Name>}}` embeds a whole declaration and `{{snip <path> <first> <last>}}` a range of lines. `[build.py:snippet]`
- `#code:<path>:<Name>` links to a declaration, such as `#code:manager.go:Options.Keys`; names are functions, `Type.Method`, types, constants, variables, struct fields and interface methods. `[build.py:line]` `[build.py:members]`
- `template.html` holds the pages, `style.css` the look, `app.js` the behaviour. `[template.html:v-start]` `[style.css:root]` `[app.js:V]`
- `content.json`: the lessons with their quizzes, the map, the life of a licence and the exercises. `[build.py:content]`
- `evaluate(i, cfg)`: the rules of `status.go` in JavaScript, for the playground. `[rules.js:evaluate]`
- `DATA`: what `build.py` hands to the page: files with notes, symbols, link targets, and which file uses which. `[build.py:data]` `[build.py:uses]`
- `LESSONS` and `PAGES`: the reading route, from `content.json`, and the pages. `[app.js:LESSONS]` `[app.js:PAGES]`

## Invariants
- Never edit `index.html` by hand: every build overwrites it. `[build.py:t]`
- Every file that git tracks outside `docs/` needs notes, except `README.md`, `LICENSE` and the `CLAUDE.md` files; otherwise the build stops. `[build.py:missing]`
- The notes of a file must cover all its lines in order, without gaps. `[build.py:files]`
- The embedded code must equal the source exactly; the build asserts it. `[build.py:code]`
- Pages name code by declaration, not by line number. The build stops when a name is gone or declared twice in the file, when the text of an exercise is not in the source exactly once, or when a test it names is gone. `[build.py:line]` `[build.py:content]`
- The build does not check `{{snip}}` line ranges: use them only where no declaration fits. `[build.py:snippet]`
- Every file with notes has exactly one place in the lessons of `content.json`; otherwise the build stops. `[build.py:route]`
- `rules.js` mirrors `Product.Evaluate` by hand, and `reasons` in `app.js` lists the same questions in the same order: change both together with `status.go`. No check in this repository compares them. `[rules.js:evaluate]` `[app.js:playground]`
- A build that passes proves the notes are complete, not that they are true: reread the notes and pages near a change. `[build.py:notes]`
- `compat_test.go` must keep a `v010Licence` constant: the guide's sample licence is read from it, and the first lab holds the matching public key. `[build.py:lic]` `[app.js:PUB]`

## Side Effects
- The page needs no network: fonts, styles, code and notes are inside `index.html`. `[build.py:font]`
- Building runs `git ls-files`, reads the module's source and writes `index.html`. `[build.py:tracked]` `[build.py:t]`
- The page saves the reader's state in the browser's `localStorage` under `golic.*`. `[app.js:store]`

## Verification
- Run: `python3 docs/onboarding/build.py`, then open `index.html` and check that the browser console shows no errors. After a change to the page, also look at it in both lights and on a narrow screen. CI builds the guide too and fails when the result differs from the committed page.
