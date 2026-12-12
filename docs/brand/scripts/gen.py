import math, os
OUT=os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
BLUE,LIME,INK,WHITE,NIGHT="#2E36D9","#D4F45A","#15172B","#FFFFFF","#0E0F1E"
f=lambda v: f"{v:.2f}".rstrip('0').rstrip('.')

def s_path(w, x0=0):
    h=w/2; rx=15.5-h; ry=(20-h)/2; cx=x0+15.5; c1=h+ry; c2=20+ry
    a=math.radians(-30); b=math.radians(150)
    return (f"M{f(cx+rx*math.cos(a))} {f(c1+ry*math.sin(a))} A{f(rx)} {f(ry)} 0 1 0 {f(cx)} 20 "
            f"A{f(rx)} {f(ry)} 0 1 1 {f(cx+rx*math.cos(b))} {f(c2+ry*math.sin(b))}")

def letters(w):
    h=w/2
    n_r=(36-w)/2
    R=20-h
    return [  # (outer width, path builder(x0), extra dot?)
      (31, lambda x: s_path(w,x), None),
      (36, lambda x: f"M{f(x+h)} {f(h)} V{f(40-h)} M{f(x+h)} {f(h+n_r)} A{f(n_r)} {f(n_r)} 0 0 1 {f(x+36-h)} {f(h+n_r)} V{f(40-h)}", None),
      (w, lambda x: f"M{f(x+h)} {f(h)} V{f(40-h)}", "dot"),
      (40, lambda x: f"M{f(x+h)} {f(h)} V{f(60-h)} M{f(x+h)} 20 A{f(R)} {f(R)} 0 1 1 {f(x+h)} 20.01", None),
      (40, lambda x: f"M{f(x+h)} {f(h)} V{f(60-h)} M{f(x+h)} 20 A{f(R)} {f(R)} 0 1 1 {f(x+h)} 20.01", None),
      (w, lambda x: f"M{f(x+h)} {f(-16+h)} V{f(40-h)}", None),
      (40, lambda x: f"M{f(x+h)} 20 H{f(x+40-h)} A{f(R)} {f(R)} 0 1 0 {f(x+20+R*math.cos(math.pi/4))} {f(20+R*math.sin(math.pi/4))}", None),
    ]

def wordmark(w, gap, color, cut=False):
    """Returns (svg inner, width). Monoline geometric lowercase 'snipple', x-height 40, baseline y=40."""
    x=0; paths=[]; dots=[]
    for i,(wd,fn,extra) in enumerate(letters(w)):
        d=fn(x)
        if i==0 and cut:
            paths.append(f'<path d="{d}" mask="url(#cut)"/>')
        else:
            paths.append(f'<path d="{d}"/>')
        if extra: dots.append(f'<circle cx="{f(x+w/2)}" cy="{f(-16+w*0.62)}" r="{f(w*0.62)}" fill="{color}" stroke="none"/>')
        x+=wd+gap
    width=x-gap
    mask=('<mask id="cut" maskUnits="userSpaceOnUse" x="-10" y="-30" width="60" height="100"><rect x="-10" y="-30" width="60" height="100" fill="#fff"/>'
          f'<path d="M-4 31 L35 9" stroke="#000" stroke-width="{f(w*0.45)}"/></mask>') if cut else ""
    g=f'{mask}<g fill="none" stroke="{color}" stroke-width="{f(w)}" stroke-linecap="round" stroke-linejoin="round">{"".join(paths)}</g>{"".join(dots)}'
    return g,width

# ---- marks, 48x48 ----
def mark_clip(card, snip):
    return (f'<g transform="translate(-2 0)"><path d="M16 6H26L38 18V40A6 6 0 0 1 32 46H16A6 6 0 0 1 10 40V12A6 6 0 0 1 16 6Z" fill="{card}"/>'
            f'<path d="M32 3H41V12Z" fill="{snip}" stroke="{snip}" stroke-width="2.4" stroke-linejoin="round"/></g>')
def mark_bubble(body, pill):
    return (f'<path d="M15 7H33A9 9 0 0 1 42 16V27A9 9 0 0 1 33 36H24L13.5 44.5A1 1 0 0 1 12 43.7V36A9 9 0 0 1 6 27V16A9 9 0 0 1 15 7Z" fill="{body}"/>'
            f'<rect x="13" y="18" width="16" height="7.5" rx="3.75" fill="{pill}"/><rect x="31.5" y="18" width="4" height="7.5" rx="2" fill="{pill}" opacity=".55"/>')
def mark_cut_s(color):
    w=11; d=s_path(w,0)
    return (f'<mask id="cm" maskUnits="userSpaceOnUse" x="0" y="0" width="48" height="48"><rect width="48" height="48" fill="#fff"/>'
            f'<path d="M3 34L45 14" stroke="#000" stroke-width="4.5"/></mask>'
            f'<g mask="url(#cm)"><g transform="translate(8.5 4)" fill="none" stroke="{color}" stroke-width="{w}" stroke-linecap="round"><path d="{d}"/></g></g>')

def svg(vb, inner, title, w=None, h=None, bg=None):
    size=f' width="{w}" height="{h}"' if w else ""
    b=f'<rect x="{vb[0]}" y="{vb[1]}" width="{vb[2]}" height="{vb[3]}" fill="{bg}"/>' if bg else ""
    return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{" ".join(map(f,vb))}"{size} role="img"><title>{title}</title>{b}{inner}</svg>\n'

def write(path, s):
    open(os.path.join(OUT,path),"w").write(s)

dirs={
 "a-clip":  dict(mark=lambda dark: mark_clip(WHITE if dark else BLUE, LIME if dark else BLUE), w=9, gap=6, cut=False),
 "b-bubble":dict(mark=lambda dark: mark_bubble(WHITE if dark else BLUE, BLUE if dark else LIME), w=6.5, gap=8, cut=False),
 "c-cut-s": dict(mark=lambda dark: mark_cut_s(WHITE if dark else BLUE), w=9, gap=6, cut=True),
}
for name,d in dirs.items():
    # "-dark" sits on night; "-reverse" is the same art with no ground, for ultramarine or photos
    for dark,sfx,bg in ((False,"",None),(True,"-dark",NIGHT),(True,"-reverse",None)):
        txt=WHITE if dark else INK
        write(f"logo/{name}-mark{sfx}.svg", svg((0,0,48,48), d["mark"](dark), "Snipple", bg=bg))
        wm,ww=wordmark(d["w"],d["gap"],txt,d["cut"])
        write(f"logo/{name}-wordmark{sfx}.svg", svg((-8,-24,ww+16,92), wm, "Snipple", bg=bg))
        # lockup: mark 64 tall, centred on the x-height
        sc=64/48
        lock=f'<g transform="translate(0 -12) scale({f(sc)})">{d["mark"](dark)}</g><g transform="translate(80 0)">{wm}</g>'
        write(f"logo/{name}-lockup{sfx}.svg", svg((-8,-24,80+ww+16,92), lock, "Snipple", bg=bg))

# ---- Android adaptive icon (108dp canvas, safe zone = 66dp circle at centre) ----
def clip_at(cx, cy, size, card, snip):
    s=size/48; return f'<g transform="translate({f(cx-24*s)} {f(cy-24*s)}) scale({f(s)})">{mark_clip(card,snip)}</g>'
write("icon/ic_launcher_background.svg", svg((0,0,108,108), "", "Snipple icon background", 108,108, bg=BLUE))
write("icon/ic_launcher_foreground.svg", svg((0,0,108,108), clip_at(54,54,60,WHITE,LIME), "Snipple icon foreground", 108,108))
write("icon/ic_launcher_monochrome.svg", svg((0,0,108,108), clip_at(54,54,60,"#000","#000"), "Snipple themed icon", 108,108))
write("icon/ic_launcher_playstore.svg", svg((0,0,512,512), clip_at(256,256,300,WHITE,LIME), "Snipple", 512,512, bg=BLUE))
write("icon/favicon.svg", '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48"><title>Snipple</title>'
      f'<rect width="48" height="48" rx="11" fill="{BLUE}"/>{clip_at(24,24,38,WHITE,LIME)}</svg>\n')

# ---- Play feature graphic 1024x500 ----
wm,ww=wordmark(9,6,WHITE)
FONT="Figtree, 'Helvetica Neue', Arial, sans-serif"
fg=f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 500" width="1024" height="500" role="img"><title>Snipple feature graphic</title>
<style>@import url('https://fonts.googleapis.com/css2?family=Figtree:wght@500;700&amp;display=block');text{{font-family:{FONT}}}</style>
<rect width="1024" height="500" fill="{BLUE}"/>
<g transform="translate(72 118)"><g transform="translate(0 -12) scale(1.333)">{mark_clip(WHITE,LIME)}</g><g transform="translate(80 0)">{wm}</g></g>
<text x="72" y="268" fill="{WHITE}" font-size="44" font-weight="700" letter-spacing="-0.5">Find that reel.</text>
<text x="72" y="320" fill="{WHITE}" font-size="44" font-weight="700" letter-spacing="-0.5">Even if you only half</text>
<text x="72" y="372" fill="{WHITE}" font-size="44" font-weight="700" letter-spacing="-0.5">remember it.</text>
<g transform="translate(640 46)">
 <rect x="0" y="0" width="300" height="500" rx="40" fill="{NIGHT}"/>
 <rect x="12" y="12" width="276" height="490" rx="30" fill="#F8F8F5"/>
 <rect x="30" y="52" width="240" height="48" rx="24" fill="#FFFFFF" stroke="#E2E3EA" stroke-width="2"/>
 <text x="52" y="83" fill="{INK}" font-size="17" font-weight="500">that pasta place reel</text>
 <rect x="30" y="122" width="240" height="118" rx="18" fill="#FFFFFF" stroke="{BLUE}" stroke-width="3"/>
 <rect x="46" y="138" width="56" height="86" rx="10" fill="#E4E6FF"/>
 <rect x="116" y="144" width="120" height="12" rx="6" fill="{INK}"/>
 <rect x="116" y="168" width="138" height="10" rx="5" fill="#C9CBD8"/>
 <rect x="114" y="188" width="96" height="18" rx="6" fill="{LIME}"/>
 <rect x="118" y="194" width="84" height="6" rx="3" fill="{INK}" opacity=".7"/>
 <rect x="30" y="258" width="240" height="118" rx="18" fill="#FFFFFF" stroke="#E2E3EA" stroke-width="2"/>
 <rect x="46" y="274" width="56" height="86" rx="10" fill="#EEF0F5"/>
 <rect x="116" y="280" width="104" height="12" rx="6" fill="{INK}" opacity=".8"/>
 <rect x="116" y="304" width="130" height="10" rx="5" fill="#C9CBD8"/>
</g>
</svg>
'''
write("store/feature-graphic.svg", fg)
print("ok")
