#!/usr/bin/env python3
"""OKLCH 12-step scales for Snipple palettes, with sRGB gamut clipping and WCAG contrast.

Usage: palette.py <hue> <peak_chroma> [name]   prints a 12-step scale as hex, light theme.
Import scale(hue, chroma) from other scripts to build full palettes.
"""
import math, sys

def _lin(c):  # sRGB gamma decode
    return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4

def _gam(c):  # sRGB gamma encode
    return 12.92 * c if c <= 0.0031308 else 1.055 * c ** (1 / 2.4) - 0.055

def oklch_to_rgb(L, C, h):
    a, b = C * math.cos(math.radians(h)), C * math.sin(math.radians(h))
    l_ = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3
    m_ = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3
    s_ = (L - 0.0894841775 * a - 1.2914855480 * b) ** 3
    r = 4.0767416621 * l_ - 3.3077115913 * m_ + 0.2309699292 * s_
    g = -1.2684380046 * l_ + 2.6097574011 * m_ - 0.3413193965 * s_
    bl = -0.0041960863 * l_ - 0.7034186147 * m_ + 1.7076147010 * s_
    return r, g, bl

def in_gamut(rgb):
    return all(-1e-4 <= x <= 1 + 1e-4 for x in rgb)

def oklch_hex(L, C, h):
    """Hex for an OKLCH colour; chroma is reduced until it fits sRGB (keeps lightness and hue)."""
    while C > 0 and not in_gamut(oklch_to_rgb(L, C, h)):
        C -= 0.002
    r, g, b = (min(1, max(0, _gam(min(1, max(0, x))))) for x in oklch_to_rgb(L, max(C, 0), h))
    return "#%02X%02X%02X" % tuple(round(x * 255) for x in (r, g, b))

def lum(hexc):
    h = hexc.lstrip('#')
    r, g, b = (_lin(int(h[i:i + 2], 16) / 255) for i in (0, 2, 4))
    return 0.2126 * r + 0.7152 * g + 0.0722 * b

def contrast(a, b):
    x, y = sorted([lum(a), lum(b)], reverse=True)
    return (x + 0.05) / (y + 0.05)

# Radix-style roles: 1-2 backgrounds, 3-5 component fills, 6-8 borders, 9 solid, 10 hover, 11 low-contrast text, 12 high-contrast text.
LIGHT_L = [0.993, 0.982, 0.962, 0.938, 0.908, 0.870, 0.815, 0.745, 0.680, 0.640, 0.480, 0.260]
CHROMA_SHAPE = [0.05, 0.10, 0.20, 0.32, 0.45, 0.55, 0.65, 0.80, 1.00, 0.95, 0.75, 0.45]

def scale(hue, peak, solid_L=None, drift=0.0):
    """12 light-theme steps. solid_L lifts step 9 (yellow and amber solids sit high and take dark text).
    drift turns the hue of steps 10-12 by up to that many degrees (negative = warmer for yellows),
    as Radix and Tailwind do so dark yellows don't go olive."""
    Ls = list(LIGHT_L)
    if solid_L:
        Ls[8], Ls[9] = solid_L, solid_L - 0.04
    return [oklch_hex(L, peak * k, hue + drift * max(0, i - 8) / 3) for i, (L, k) in enumerate(zip(Ls, CHROMA_SHAPE))]

def neutral(hue, chroma=0.006):
    """A gray scale tinted toward the accent's hue (sand for yellow, sage for teal, slate for blue)."""
    return [oklch_hex(L, chroma * (0.5 if i < 2 else 1), hue) for i, L in enumerate(LIGHT_L)]

assert oklch_hex(1, 0, 0) == "#FFFFFF" and oklch_hex(0, 0, 0) == "#000000"
assert abs(contrast("#000000", "#FFFFFF") - 21) < 0.01

if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    s = scale(float(sys.argv[1]), float(sys.argv[2]))
    for i, c in enumerate(s, 1):
        print(f"{i:>2} {c}  ink {contrast(c, '#111111'):5.2f}  white {contrast(c, '#FFFFFF'):5.2f}")
