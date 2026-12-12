"""Snipple store art: Play feature graphic (1024x500), Play screenshots (1080x1920), favicon.ico, apple-touch-icon.
Pages are drawn in HTML at 1px = 1dp and rendered by headless Chrome, so the real fonts and components show.
Run: python3 docs/brand/scripts/store.py  -> writes docs/brand/store/*.png and docs/brand/icon/{favicon.ico,apple-touch-icon.png}.
Fonts come from Google Fonts at render time (needs network)."""
import struct, subprocess, sys, tempfile
from pathlib import Path
from logo import glyph, tile, WORDMARK_D, UPM, INK, WHITE, YELLOW

ROOT = Path(__file__).resolve().parent.parent
CHROME = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
PAPER, SEC, LINE, HL = '#FAF9F6', '#6B6862', '#E8E6E1', '#FFF1A6'
THUMB = dict(pasta='linear-gradient(160deg,#E9805B,#7A2E22)', money='linear-gradient(160deg,#5B8DB0,#13324A)',
             goa='linear-gradient(160deg,#6CC3B5,#1D4F5E)', reel='linear-gradient(170deg,#F0A36B 0%,#B8513A 45%,#3A1A14 100%)')

HEAD = '''<!doctype html><html><head><meta charset="utf-8">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Fraunces:ital,opsz,wght,SOFT@1,9..144,500,100&family=Hanken+Grotesk:wght@400;500;600;700;800&display=block">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Material+Symbols+Rounded:opsz,wght,FILL@24,400..500,0..1&display=block">
<style>
body{margin:0}
*{box-sizing:border-box}
.t{font-family:'Hanken Grotesk',sans-serif;color:#1C1B18}
.ms{font-family:'Material Symbols Rounded';font-size:24px;line-height:1;font-variation-settings:'FILL' 0,'wght' 400,'opsz' 24;display:inline-block;vertical-align:middle}
.ms.f{font-variation-settings:'FILL' 1,'wght' 500,'opsz' 24}
.quote{font-family:'Fraunces',serif;font-style:italic;font-weight:500;font-variation-settings:'SOFT' 100}
.hl{background:#FFF1A6;color:#1C1B18;border-radius:4px;padding:0 3px;margin:0 -1px;-webkit-box-decoration-break:clone;box-decoration-break:clone}
.mk{background:#FFE14D;color:#1C1B18;border-radius:6px;padding:0 6px;margin:0 -2px;-webkit-box-decoration-break:clone;box-decoration-break:clone}
.cap{font:500 13px/18px 'Hanken Grotesk';color:#6B6862}
.card{background:#fff;color:#1C1B18;border-radius:16px;box-shadow:inset 0 0 0 1px #E8E6E1}
.chip{height:32px;border-radius:8px;padding:0 12px;display:inline-flex;align-items:center;font:500 14px 'Hanken Grotesk';box-shadow:inset 0 0 0 1px #E8E6E1;white-space:nowrap}
.chip.on{background:#1C1B18;color:#FAF9F6;box-shadow:none}
.search{height:56px;border-radius:28px;background:#fff;color:#1C1B18;box-shadow:inset 0 0 0 2px #1C1B18;display:flex;align-items:center;gap:12px;padding:0 18px;font:500 16px 'Hanken Grotesk'}
.btn{height:48px;border-radius:12px;display:flex;align-items:center;justify-content:center;gap:8px;font:600 15px 'Hanken Grotesk'}
.toast{background:#1C1B18;color:#F2F0EA;border-radius:16px;display:flex;align-items:center;gap:12px;padding:10px 14px 10px 10px;font:500 14px/20px 'Hanken Grotesk'}
</style></head><body>'''
TAIL = '</body></html>'

def ms(n, fill=False, size=24, color=None):
    return f'<span class="ms{" f" if fill else ""}" style="font-size:{size}px{";color:" + color if color else ""}">{n}</span>'
def th(k, w, h, r=8): return f'<div style="width:{w}px;height:{h}px;border-radius:{r}px;background:{THUMB[k]};flex:none"></div>'
def wordmark(color, h):   # outlined wordmark, h = font size in px
    w = round(2988 * h / UPM) + 4
    return f'<svg width="{w}" height="{round(h * 1.25)}" viewBox="0 {-h} {w} {round(h * 1.25)}" style="display:block"><path transform="scale({h / UPM:.5f})" d="{WORDMARK_D}" fill="{color}"/></svg>'
def mark(s, tile_=True): return f'<svg width="{s}" height="{s}" viewBox="0 0 100 100" style="display:block;flex:none">{tile() if tile_ else glyph()}</svg>'

def quote_a(q, title, meta, thumb, size=20):
    return f'''<div class="card" style="padding:16px"><div class="quote" style="font-size:{size}px;line-height:{round(size * 1.3)}px">{q}</div>
<div style="display:flex;gap:12px;align-items:center;margin-top:14px">{th(thumb, 36, 48, 6)}<div><div style="font:600 15px/20px 'Hanken Grotesk'">{title}</div><div class="cap">{meta}</div></div></div></div>'''

PASTA_Q = '“Honestly the best <span class="hl">pasta</span> in Bandra, and it’s <span class="hl">right by the station</span>.”'

# ---------- screens (360 x 760 dp app content) ----------
def sb(dark=False):
    c = '#F2F0EA' if dark else '#1C1B18'
    return f'<div style="height:28px;display:flex;justify-content:space-between;align-items:center;padding:0 20px;font:600 12px Hanken Grotesk;color:{c}"><span>9:41</span><span>{ms("signal_cellular_4_bar", True, 14)} {ms("battery_full", True, 14)}</span></div>'

def screen_find():
    c1 = quote_a(PASTA_Q, 'Mumbai food crawl, part 3', 'Instagram · said at 0:42', 'pasta')
    c2 = quote_a('“Get off at the <span class="hl">station</span>, walk two minutes, it’s the tiny <span class="hl">pasta</span> counter.”', 'Hidden cafés you have to try', 'TikTok · said at 1:05', 'goa')
    return f'''<div class="t" style="width:360px;height:760px;background:{PAPER}">{sb()}
<div style="padding:8px 16px 0"><div class="search">{ms("arrow_back")}<span style="flex:1">that pasta place near the station</span>{ms("close", size=20)}</div>
<div style="display:flex;gap:8px;margin:12px 0 14px"><span class="chip on">All apps</span><span class="chip">Instagram</span><span class="chip">TikTok</span><span class="chip">This year</span></div>
<div class="cap" style="margin-bottom:10px">3 saves</div>
<div style="display:flex;flex-direction:column;gap:12px">
{c1}
{c2}
<div style="display:flex;gap:14px;align-items:center;padding:6px 0">{th("money", 48, 64)}<div><div style="font:600 15px/20px Hanken Grotesk">Five-minute aglio e olio</div><div class="cap">YouTube · in the caption</div></div></div>
</div></div></div>'''

def screen_share():
    apps = [('content_copy', 'Copy link'), ('nearby', 'Nearby'), ('chat', 'Messages'), ('sticky_note_2', 'Notes')]
    row = ''.join(f'<div style="width:64px;text-align:center;font:500 12px/16px Hanken Grotesk;color:#3A3833"><div style="width:52px;height:52px;border-radius:26px;background:#EEECE7;margin:0 auto 6px;display:flex;align-items:center;justify-content:center">{ms(i, size=24, color="#3A3833")}</div>{n}</div>' for i, n in apps)
    return f'''<div class="t" style="width:360px;height:560px;background:{THUMB["reel"]};position:relative;overflow:hidden">{sb(True)}
<div style="position:absolute;left:16px;right:16px;bottom:292px">
<div class="toast">{th("pasta", 28, 36, 5)}<span>Saved to Snipple</span><span style="margin-left:auto;font-weight:700;text-decoration:underline;text-underline-offset:3px">Add a note</span></div></div>
<div style="position:absolute;left:0;right:0;bottom:0;height:276px;background:#FFFFFF;border-radius:24px 24px 0 0;padding:8px 20px 0">
<div style="width:36px;height:4px;border-radius:2px;background:#E8E6E1;margin:4px auto 14px"></div>
<div style="display:flex;gap:12px;align-items:center;margin-bottom:18px">{th("pasta", 40, 52, 6)}<div><div style="font:600 15px/20px Hanken Grotesk">Mumbai food crawl, part 3</div><div class="cap">instagram.com</div></div></div>
<div class="cap" style="margin-bottom:10px;font-weight:600">Pinned</div>
<div style="display:flex;gap:10px;align-items:flex-start">
<div style="width:64px;text-align:center;font:700 12px/16px Hanken Grotesk"><div style="width:52px;height:52px;margin:0 auto 6px;border-radius:26px;box-shadow:0 0 0 3px #1C1B18;overflow:hidden">{mark(52)}</div>Snipple</div>{row}</div></div></div>'''

def screen_item():
    line = lambda ts, txt: f'<div style="display:flex;gap:12px"><span class="cap" style="width:30px;flex:none">{ts}</span><span style="font:400 15px/21px Hanken Grotesk;color:#6B6862">{txt}</span></div>'
    return f'''<div class="t" style="width:360px;height:760px;background:{PAPER}">{sb()}
<div style="display:flex;justify-content:space-between;padding:8px 12px">{ms("arrow_back")}<span>{ms("share", size=22)} &nbsp; {ms("more_vert", size=22)}</span></div>
<div style="padding:4px 16px 0;display:flex;flex-direction:column;gap:14px">
<div class="card" style="padding:16px">
<div style="display:flex;gap:12px;align-items:center;margin-bottom:12px">{th("money", 36, 48, 6)}<div><div style="font:600 15px/20px Hanken Grotesk">Compound interest in 60 seconds</div><div class="cap">Instagram · @moneywithmira</div></div></div>
{line("0:11", "So you put in a thousand rupees, right?")}
<div style="display:flex;gap:12px;margin:6px 0"><span class="cap" style="width:30px;flex:none;padding-top:5px;color:#1C1B18;font-weight:700">0:14</span><span class="quote" style="font-size:23px;line-height:30px">“That's <span class="hl">compound interest</span>: your money starts making its own money.”</span></div>
{line("0:17", "And the earlier you start, the bigger it gets.")}</div>
<div class="btn" style="background:#1C1B18;color:#fff">{ms("open_in_new", size=20)} Open in Instagram</div>
<div><div style="font:600 18px/24px Hanken Grotesk;margin-bottom:6px">Summary</div><div style="font:400 16px/24px Hanken Grotesk;color:#3A3833">A one-minute explainer: interest earns interest, so starting at 22 instead of 30 roughly doubles what you end up with.</div></div>
<div style="display:flex;gap:8px"><span class="chip">{ms("edit_note", size=18)}&nbsp;Note</span><span class="chip">{ms("notifications", size=18)}&nbsp;Remind me</span><span class="chip">{ms("folder", size=18)}&nbsp;Money</span></div>
</div></div>'''

SHOTS = [('Find that reel. Even if you only <span class="mk">half remember</span> it.', screen_find),
         ('Save from Instagram, TikTok or YouTube in <span class="mk">one tap</span>.', screen_share),
         ('It listens, so search finds <span class="mk">what was said</span>.', screen_item)]

def screenshot(i):
    cap, scr = SHOTS[i]
    return f'''<div class="t" style="width:360px;height:640px;background:{PAPER};position:relative;overflow:hidden">
<div style="padding:30px 26px 0;font:800 27px/33px 'Hanken Grotesk';letter-spacing:-0.03em">{cap}</div>
<div style="position:absolute;left:30px;top:176px;width:300px;height:520px;border-radius:30px;overflow:hidden;box-shadow:0 0 0 1px #E8E6E1,0 18px 40px rgba(28,27,24,.12)">
<div style="transform:scale({300 / 360:.4f});transform-origin:0 0">{scr()}</div></div></div>'''

# ---------- feature graphic options (1024 x 500) ----------
HEADLINE = 'Find that reel. Even if you only <span class="mk">half remember</span> it.'
def lockup(color, s=44, gap=12):
    return f'<div style="display:flex;align-items:center;gap:{gap}px">{mark(s, color != WHITE) if color != WHITE else mark(s + 8, False)}{wordmark(color, round(s * 0.82))}</div>'
def fg_quote():    # F1: ink, headline left, quote card right
    q = quote_a(PASTA_Q, 'Mumbai food crawl, part 3', 'Instagram · said at 0:42', 'pasta', size=23)
    return f'''<div class="t" style="width:1024px;height:500px;background:{INK};position:relative;overflow:hidden;color:#F2F0EA">
<div style="position:absolute;left:72px;top:72px">{lockup(WHITE, 40)}</div>
<div style="position:absolute;left:72px;top:170px;width:470px;font:800 46px/52px 'Hanken Grotesk';letter-spacing:-0.03em">{HEADLINE}</div>
<div style="position:absolute;left:600px;top:112px;width:360px;transform:rotate(-3deg)"><div style="margin-bottom:14px" class="search">{ms("search")}<span style="color:#1C1B18">that pasta place near the station</span></div>{q}</div></div>'''
def fg_search():   # F2: paper, search-led, centred
    q = quote_a(PASTA_Q, 'Mumbai food crawl, part 3', 'Instagram · said at 0:42', 'pasta', size=23)
    return f'''<div class="t" style="width:1024px;height:500px;background:{PAPER};position:relative;overflow:hidden">
<div style="position:absolute;left:72px;top:64px">{lockup(INK, 40)}</div>
<div style="position:absolute;left:72px;top:160px;width:420px;font:800 46px/52px 'Hanken Grotesk';letter-spacing:-0.03em">{HEADLINE}</div>
<div style="position:absolute;left:560px;top:96px;width:392px"><div class="search" style="margin-bottom:14px;box-shadow:inset 0 0 0 2px #1C1B18,0 12px 30px rgba(28,27,24,.10)">{ms("search")}<span>that pasta place near the station</span></div>
<div style="box-shadow:0 18px 40px rgba(28,27,24,.12);border-radius:16px">{q}</div></div></div>'''
def fg_mark():     # F3: ink, giant split bookmark
    return f'''<div class="t" style="width:1024px;height:500px;background:{INK};position:relative;overflow:hidden;color:#F2F0EA">
<svg style="position:absolute;left:600px;top:-40px" width="520" height="520" viewBox="0 0 100 100">{glyph()}</svg>
<div style="position:absolute;left:72px;top:72px">{wordmark(WHITE, 40)}</div>
<div style="position:absolute;left:72px;top:170px;width:500px;font:800 50px/56px 'Hanken Grotesk';letter-spacing:-0.03em">{HEADLINE}</div></div>'''
def readme_hero():  # README hero: the search and the line that answered it, no headline (the README's H2 carries it)
    q = quote_a(PASTA_Q, 'Mumbai food crawl, part 3', 'Instagram · said at 0:42', 'pasta', size=23)
    return f'''<div class="t" style="width:880px;height:400px;background:{INK};position:relative;overflow:hidden">
<div style="position:absolute;left:250px;top:56px;width:380px"><div class="search" style="margin-bottom:16px">{ms("search")}<span>that pasta place near the station</span></div>
<div style="box-shadow:0 18px 40px rgba(0,0,0,.35);border-radius:16px">{q}</div>
<div style="font:500 13px Hanken Grotesk;color:#A8A49C;text-align:center;margin-top:16px">Found by what was said, 42 seconds in</div></div></div>'''

FEATURE = {'F1-quote': fg_quote, 'F2-search': fg_search, 'F3-mark': fg_mark}

# ---------- render ----------
def render(html, out, w, h, scale=1, clear=False):
    with tempfile.NamedTemporaryFile('w', suffix='.html', delete=False) as f:
        f.write(HEAD + html + TAIL)
    subprocess.run([CHROME, '--headless', '--disable-gpu', '--hide-scrollbars', '--virtual-time-budget=8000',
                    f'--force-device-scale-factor={scale}', *(['--default-background-color=00000000'] if clear else []), f'--screenshot={out}', f'--window-size={w},{h}', f'file://{f.name}'],
                   capture_output=True, check=True)
    Path(f.name).unlink()

def ico(pngs, out):
    # ICO holding PNG images (supported since Windows Vista and by every browser).
    head = struct.pack('<HHH', 0, 1, len(pngs)); off = 6 + 16 * len(pngs); dirs = b''; data = b''
    for size, path in pngs:
        b = Path(path).read_bytes()
        dirs += struct.pack('<BBBBHHII', size % 256, size % 256, 0, 0, 1, 32, len(b), off + len(data)); data += b
    Path(out).write_bytes(head + dirs + data)

def main(feature='F1-quote'):
    store, icon = ROOT / 'store', ROOT / 'icon'
    store.mkdir(exist_ok=True)
    render(FEATURE[feature](), store / 'feature-graphic.png', 1024, 500)
    render(readme_hero(), store / 'readme-hero.png', 880, 400, scale=2)
    for i in range(3):
        render(screenshot(i), store / f'screenshot-{i + 1}.png', 360, 640, scale=3)   # 1080 x 1920
    tmp = Path(tempfile.mkdtemp())
    favicon = (icon / 'favicon.svg').read_text()
    for s in (16, 32, 48):
        svg = favicon.replace('width="32" height="32"', f'width="{s}" height="{s}" style="display:block"', 1)
        render(svg, tmp / f'{s}.png', s, s, clear=True)
    ico([(s, tmp / f'{s}.png') for s in (16, 32, 48)], icon / 'favicon.ico')
    render(f'<svg width="180" height="180" viewBox="0 0 100 100" style="display:block">{tile(rx=0)}</svg>', icon / 'apple-touch-icon.png', 180, 180)
    for p in sorted(list(store.glob('*.png')) + [icon / 'favicon.ico', icon / 'apple-touch-icon.png']):
        print(p.relative_to(ROOT.parent.parent))

if __name__ == '__main__':
    main(*sys.argv[1:])
