"""Snipple logo, chosen 2026-12-13 (logo lab round 13, "13d ink"): a bookmark split in two.
Top piece = saved (white), bottom piece = found (highlighter yellow), a gap between, tilted 8 degrees, on an ink tile.
Run: python3 docs/brand/scripts/logo.py  -> writes docs/brand/logo/* and docs/brand/icon/*.
Pieces are plain paths (no clip paths) so Android Studio's SVG -> VectorDrawable import keeps them."""
from pathlib import Path

INK, WHITE, YELLOW = '#1C1B18', '#FFFFFF', '#FFE14D'
ROOT = Path(__file__).resolve().parent.parent

# Glyph in a 100-unit tile. Bookmark x 28..72, y 16..85, notch to 73, top corners r6.
# Split lines: y = 56 - 0.06x (end of saved), y = 59.5 - 0.06x (start of found): a 3.5-unit gap.
SAVED = 'M34 16H66A6 6 0 0 1 72 22V51.68L28 54.32V22A6 6 0 0 1 34 16Z'
FOUND = 'M28 57.82L72 55.18V85L50 73L28 85Z'
TILT = 'rotate(8 50 50)'

def glyph(top=WHITE, bottom=YELLOW):
    return f'<g transform="{TILT}"><path d="{SAVED}" fill="{top}"/><path d="{FOUND}" fill="{bottom}"/></g>'

def svg(w, h, inner, title, vb=None):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="{vb or f"0 0 {w} {h}"}" '
            f'role="img" aria-label="{title}"><title>{title}</title>{inner}</svg>\n')

def tile(rx=22, scale=1.0):
    # scale > 1 enlarges the glyph about the centre for tiny sizes (favicon).
    g = glyph() if scale == 1 else f'<g transform="translate(50 50) scale({scale}) translate(-50 -50)">{glyph()}</g>'
    return f'<rect width="100" height="100" rx="{rx}" fill="{INK}"/>{g}'

# Wordmark: Hanken Grotesk 800, tracking -0.045em, lowercase, outlined by outline_wordmark.py (no font needed).
from wordmark_path import D as WORDMARK_D, UPM, WIDTH as WORDMARK_W
def wordmark(color, x, y, size):
    # (x, y) is the baseline start, as with <text>.
    return f'<path transform="translate({x} {y}) scale({size / UPM:.5f})" d="{WORDMARK_D}" fill="{color}"/>'

def files():
    ww = round(WORDMARK_W * 128 / UPM)   # wordmark width at 128px
    out = {
        'logo/mark.svg': svg(512, 512, tile(), 'Snipple', '0 0 100 100'),
        'logo/mark-glyph.svg': svg(512, 512, glyph(), 'Snipple mark, for dark backgrounds', '0 0 100 100'),
        'logo/mark-glyph-mono.svg': svg(512, 512, glyph(INK, INK), 'Snipple mark, one colour', '0 0 100 100'),
        'logo/wordmark-ink.svg': svg(ww + 16, 160, wordmark(INK, 8, 118, 128), 'Snipple'),
        'logo/wordmark-white.svg': svg(ww + 16, 160, wordmark(WHITE, 8, 118, 128), 'Snipple'),
        # Lockups: tile + ink wordmark on light; bare glyph + white wordmark on dark.
        'logo/lockup-light.svg': svg(210 + ww + 24, 200, f'<svg x="20" y="20" width="160" height="160" viewBox="0 0 100 100">{tile()}</svg>'
                                    + wordmark(INK, 210, 146, 128), 'Snipple'),
        'logo/lockup-dark.svg': svg(186 + ww + 32, 200, f'<rect width="{186 + ww + 32}" height="200" fill="{INK}"/>'
                                   f'<svg x="-6" y="-6" width="212" height="212" viewBox="0 0 100 100">{glyph()}</svg>'
                                   + wordmark(WHITE, 186, 146, 128), 'Snipple'),
        # Same as lockup-dark without the ink ground, for dark pages that are already dark (GitHub dark mode).
        'logo/lockup-white.svg': svg(186 + ww + 32, 200, f'<svg x="-6" y="-6" width="212" height="212" viewBox="0 0 100 100">{glyph()}</svg>'
                                    + wordmark(WHITE, 186, 146, 128), 'Snipple'),
        # Android adaptive icon: 108dp canvas, 72dp visible, 66dp safe circle. Glyph maps the 100-unit tile onto the 72dp centre.
        'icon/ic_launcher_background.svg': svg(108, 108, f'<rect width="108" height="108" fill="{INK}"/>', 'Snipple icon background'),
        'icon/ic_launcher_foreground.svg': svg(108, 108, f'<g transform="translate(18 18) scale(0.72)">{glyph()}</g>', 'Snipple icon foreground'),
        'icon/ic_launcher_monochrome.svg': svg(108, 108, f'<g transform="translate(18 18) scale(0.72)">{glyph(WHITE, WHITE)}</g>', 'Snipple themed icon'),
        # Play Store 512: full bleed, Play applies its own mask.
        'icon/ic_launcher_playstore.svg': svg(512, 512, tile(rx=0), 'Snipple', '0 0 100 100'),
        'icon/favicon.svg': svg(32, 32, tile(rx=22, scale=1.12), 'Snipple', '0 0 100 100'),
    }
    return out

def check():
    import math
    # Safe zone: every bookmark corner (rotation keeps distance) within the 66dp circle -> 45.8 units of the 100 tile.
    for x, y in [(28, 16), (72, 16), (72, 85), (28, 85), (50, 73)]:
        assert math.hypot(x - 50, y - 50) < 33 / 0.72, (x, y)

if __name__ == '__main__':
    check()
    for rel, text in files().items():
        p = ROOT / rel
        p.parent.mkdir(exist_ok=True)
        p.write_text(text)
        print(p.relative_to(ROOT.parent.parent))
