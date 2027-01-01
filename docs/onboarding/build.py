#!/usr/bin/env python3
"""Builds index.html, the onboarding guide, from the module's source and the files here.

After a code change: fix the line ranges and texts in notes-*.txt, then the pages that
mention the change (template.html, content.json; rules.js mirrors status.go), and run
    python3 docs/onboarding/build.py
It fails when a file or line has no note, when a file has no lesson, and when a page
names code that is gone. It cannot tell whether a text is still true."""
import base64, html, json, re, subprocess
from pathlib import Path
G = Path(__file__).parent; R = G.parent.parent
KW = set("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var".split())
BT = set("bool byte error int int64 string uint uint16 uint32 uintptr any true false nil iota rune append len make panic recover delete copy".split())
TOK = re.compile(r'(?P<com>//[^\n]*)|(?P<str>`[^`]*`|"(?:\\.|[^"\\\n])*"|\'(?:\\.|[^\'\\\n])+\')|(?P<num>\b0[xXoO][0-9a-fA-F]+\b|\b\d[\d_]*(?:e\d+)?\b)|(?P<id>[A-Za-z_]\w*)|(?P<ws>\s+)|(?P<op>.)')
esc = lambda s: html.escape(s, quote=False)

def md(s):
    s = esc(s)
    s = re.sub(r'`([^`]+)`', r'<code>\1</code>', s)
    return re.sub(r'\*\*([^*]+)\*\*', r'<b>\1</b>', s)

def notes():
    out, cur = [], None
    for f in ('notes-core.txt', 'notes-rest.txt'):
        for l in (G/f).read_text().splitlines():
            if l.startswith('@ '):
                cur = dict(path=l[2:].strip(), segs=[]); out.append(cur); continue
            m = re.match(r'(\d+)-(\d+) \| (.+?) \| (.+)', l)
            if not m: raise SystemExit(f'bad note: {l}')
            body, *ex = re.split(r' \|\|(?=go |why )', m[4])
            cur['segs'].append(dict(a=int(m[1]), b=int(m[2]), h=m[3], t=md(body), x=[[e.split(' ', 1)[0], md(e.split(' ', 1)[1])] for e in ex]))
    return out

files = notes()
src = {f['path']: (R/f['path']).read_text() for f in files}
tracked = set(subprocess.check_output(['git', '-C', str(R), 'ls-files'], text=True).split())
missing = {p for p in tracked if not p.startswith('docs/') and Path(p).name != 'CLAUDE.md'} - set(src) - {'README.md', 'LICENSE'}
if missing: raise SystemExit(f'files without notes: {missing}')
for f in files:
    last, n = 0, len(src[f['path']].splitlines())
    for s in f['segs']:
        if s['a'] != last + 1: raise SystemExit(f"{f['path']}: gap before line {s['a']}")
        last = s['b']
    if last != n: raise SystemExit(f"{f['path']}: notes end at {last}, file at {n}")
    f['n'] = n

# where every top-level name is declared: (package, name) -> [(path, line, is_method, text)]
pkg = lambda p: str(Path(p).parent)
defs, symbols, members = {}, [], []
def declare(p, i, name, method, text):
    defs.setdefault((pkg(p), name), []).append((p, i, method, text))
for p, t in src.items():
    if not p.endswith('.go'): continue
    test, block, owner = p.endswith('_test.go'), False, None
    for i, l in enumerate(t.splitlines(), 1):
        m = re.match(r'func (\((?:\w+ )?\*?(\w+)\) )?(\w+)', l) or None
        if m:
            sig = l.rstrip('{ ').rstrip()
            if not test: declare(p, i, m[3], bool(m[1]), sig)
            symbols.append([(m[2] + '.' if m[2] else '') + m[3], p, i])
            continue
        m = re.match(r'(type|const|var) (\w+)', l)
        if m:
            if not test: declare(p, i, m[2], False, l.rstrip('{ ').rstrip())
            symbols.append([m[2], p, i])
            if re.search(r' (struct|interface) \{$', l): owner = m[2]
            continue
        if re.match(r'(const|var) \($', l): block = True; continue
        if l == ')': block = False
        if l == '}': owner = None
        m = owner and re.match(r'\t(\w+)[ (]', l)
        if m: members.append([f'{owner}.{m[1]}', p, i]); continue
        m = block and re.match(r'\t(\w+)\b.*=', l)
        if m:
            if not test: declare(p, i, m[1], False, l.strip())
            symbols.append([m[1], p, i])

def line(p, name):
    """The line where a page's PATH:Name is declared, such as manager.go:Options.Keys."""
    at = [i for n, q, i in symbols + members if (n, q) == (name, p)]
    if len(at) != 1: raise SystemExit(f'a page names {p}:{name}: {len(at)} declarations')
    return at[0]

uses = {}  # path -> the files whose names it uses, for the map
def find(path, p, name, method):
    c = [d for d in defs.get((p, name), []) if d[2] == method]
    if (len(c) == 1 or not method) and path not in [d[0] for d in c]:  # several functions of one name: one per system
        uses.setdefault(path, set()).update(d[0] for d in c)
    return c[0] if len(c) == 1 else None

IMPORT = {'licensing': '.', 'seller': 'seller', 'online': 'online', 'filelock': 'internal/filelock'}
STD = set("bytes context ed25519 hmac rand sha256 base32 base64 hex json errors fmt io log math net http httptest os exec filepath regexp runtime slices strings sync syscall testing time unsafe".split())
links = {}  # (path, line, text) -> number; the page turns <a=NUMBER CLASS> into a link
def golines(path):
    t = src[path]; toks = [(m.lastgroup, m[0]) for m in TOK.finditer(t)]
    out, line, prev, prev2, first = [''], 1, '', '', True
    for k, (g, s) in enumerate(toks):
        if g == 'ws':
            for j, part in enumerate(s.split('\n')):
                if j: out.append(''); line += 1; first = True; prev = '' if prev != '.' else prev
                out[-1] += part
            continue
        cls, link = {'com': 'c', 'str': 's', 'num': 'n'}.get(g, ''), None
        if g == 'id':
            nxt = next((x for x in toks[k+1:k+3] if x[0] != 'ws'), ('', ''))
            if s in KW: cls = 'k'
            elif s in BT and prev != '.': cls = 'b'
            else:
                if prev == '.':
                    if prev2 in IMPORT and not (pkg(path) == '.' and not path.endswith('example_test.go')): link = find(path, IMPORT[prev2], s, False)
                    elif prev2 not in STD and nxt[1] == '(': link = find(path, pkg(path), s, True)
                elif nxt[1] != ':' and not (first and re.match(r'[ ]+[\w*\[]', ''.join(x[1] for x in toks[k+1:k+3]))):
                    link = find(path, pkg(path), s, False)
                if link and link[0] == path and link[1] == line: link = None; cls = 'd'
                elif nxt[1] == '(': cls = 'f'
                elif s[0].isupper(): cls = 't'
        for j, part in enumerate(s.split('\n')):
            if j: out.append(''); line += 1
            h = esc(part)
            if link: h = f'<a={links.setdefault((link[0], link[1], link[3]), len(links))} {cls}>{h}</a>'
            elif cls and part: h = f'<i class="{cls}">{h}</i>'
            out[-1] += h
        prev2, prev, first = (prev, s, False)
    return out

def plain(path):
    r = []
    for l in src[path].splitlines():
        m = re.match(r'(\s*(?:- )?)([\w-]+:)(.*)', l)
        r.append(f'{m[1]}<i class="k">{esc(m[2])}</i>{esc(m[3])}' if m and path.endswith('.yml') else esc(l))
    return r

code = {p: golines(p) if p.endswith('.go') else plain(p) for p in src}
for p in code:
    if len(code[p]) and code[p][-1] == '' and len(code[p]) > len(src[p].splitlines()): code[p].pop()
    got = [html.unescape(re.sub(r'<[^>]+>', '', l)) for l in code[p]]
    assert got == src[p].splitlines(), p
for f in files:
    for s in f['segs']: s['c'] = code[f['path']][s['a']-1:s['b']]

def anchor(m):
    p, n, sig = list(links)[int(m[1])]
    return f'<a class="{m[2]}" href="#code:{p}:{n}" title="{html.escape(sig)}&#10;{p}, line {n}">'

def snippet(m):
    """{{snip PATH Name}} is a whole declaration, {{snip PATH FIRST LAST}} a range of lines."""
    p, a = m[1], m[2]
    if m[3]: a, b = int(a), int(m[3])
    else:
        a = b = line(p, a); rows = src[p].splitlines()
        if rows[a-1].endswith('{'): b = a + rows[a:].index('}') + 1
    rows = ''.join(f'<span class="ln"><b>{i}</b><span>{re.sub(r"<a=([0-9]+) ([a-z])>", anchor, code[p][i-1]) or " "}</span></span>' for i in range(a, b+1))
    return f'<a class="src" href="#code:{p}:{a}">{p}, line {a}</a><pre class="code">{rows}</pre>'

content = json.loads((G/'content.json').read_text())
route = [p for l in content['lessons'] for p in l['files']]
if sorted(route) != sorted(src): raise SystemExit(f'every file needs one place in the lessons: {set(route) ^ set(src) or "one is there twice"}')
for n in sum(content['map'].values(), []):
    if n['path'] not in src: raise SystemExit(f"the map names {n['path']}")
for s in content['life']: s['line'] = line(*s['at'].split(':'))
for b in content['breaks']:
    t = src[b['path']]
    if t.count(b['from']) != 1: raise SystemExit(f"{b['path']} must contain this once: {b['from']}")
    b['line'] = t[:t.index(b['from'])].count('\n') + 1
    i = t.index(b['from']); i, j = t.rfind('\n', 0, i) + 1, t.index('\n', i + len(b['from'].rstrip('\n')))
    old = t[i:j]; new = old.replace(b['from'].rstrip('\n'), b['to'])
    b['del'], b['add'] = ([l.removeprefix('\t') for l in s.split('\n') if l.strip()] for s in (old, new))  # whole lines
    for n in b['tests']:
        if n not in [s[0] for s in symbols]: raise SystemExit(f'an exercise names {n}')

data = dict(files=files, symbols=symbols, links=list(links), uses={p: sorted(u) for p, u in uses.items() if not p.endswith('_test.go')}, total=sum(f['n'] for f in files))
font = lambda n: base64.b64encode((G/'fonts'/n).read_bytes()).decode()
named = lambda t: re.sub(r'#code:([\w./-]+):([A-Za-z][\w.]*)', lambda m: f'#code:{m[1]}:{line(m[1], m[2])}', t)
t = named((G/'template.html').read_text())
t = re.sub(r'\{\{snip (\S+) (\S+?)(?: (\d+))?\}\}', snippet, t)
assert '{{' not in t
lic = re.search(r'const v010Licence = `(.*?)`', src['compat_test.go'], re.S)[1]
js = lambda v: json.dumps(v, ensure_ascii=False).replace('</', '<\\/')
for k, v in {'STYLE': (G/'style.css').read_text(),  # first: it holds the places of the fonts
             'DISPLAY': font('display.woff2'), 'BODY': font('body.woff2'), 'MONO': font('mono.woff2'),
             'RULES': (G/'rules.js').read_text(), 'APP': named((G/'app.js').read_text()),
             'DATA': js(data), 'CONTENT': js(content), 'LICENCE': js(json.loads(lic))}.items():
    if t.count('/*%' + k + '%*/') != 1: raise SystemExit(f'{k} needs exactly one place in the page')
    t = t.replace('/*%' + k + '%*/', v)
(G/'index.html').write_text(t)
print(f"{len(files)} files, {data['total']} lines, {sum(len(f['segs']) for f in files)} notes, {len(t)//1024} KiB")
