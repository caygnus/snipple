def lum(h):
    h=h.lstrip('#'); c=[int(h[i:i+2],16)/255 for i in (0,2,4)]
    c=[x/12.92 if x<=0.04045 else ((x+0.055)/1.055)**2.4 for x in c]
    return 0.2126*c[0]+0.7152*c[1]+0.0722*c[2]
def cr(a,b):
    x,y=sorted([lum(a),lum(b)],reverse=True); return (x+0.05)/(y+0.05)
pairs=[("light","ink on paper","#15172B","#F8F8F5"),("light","ink on surface","#15172B","#FFFFFF"),
("light","muted on paper","#575B73","#F8F8F5"),("light","primary text on paper","#2E36D9","#F8F8F5"),
("light","white on primary (button)","#FFFFFF","#2E36D9"),("light","ink on highlight","#15172B","#D4F45A"),
("light","on-container on primary-container","#1C2399","#E4E6FF"),("light","error on paper","#B3261E","#F8F8F5"),
("light","highlight on paper (graphic only)","#D4F45A","#F8F8F5"),
("dark","ink on bg","#F1F2F8","#0E0F1E"),("dark","ink on surface","#F1F2F8","#191B30"),
("dark","muted on bg","#A6A9C0","#0E0F1E"),("dark","muted on surface","#A6A9C0","#191B30"),("dark","primary text on bg","#9BA2FF","#0E0F1E"),
("dark","bg on primary (button)","#0E0F1E","#9BA2FF"),("dark","bg on highlight","#0E0F1E","#D4F45A"),
("dark","on-container on primary-container","#E4E6FF","#262C8C"),("dark","error on bg","#F2B8B5","#0E0F1E"),
("brand","white on primary (icon, store)","#FFFFFF","#2E36D9"),("brand","highlight on primary (icon)","#D4F45A","#2E36D9")]
for t,n,f,b in pairs:
    r=cr(f,b); g="AAA" if r>=7 else "AA" if r>=4.5 else "AA large / UI" if r>=3 else "fail (not for text)"
    print(f"| {t} | {n} | `{f}` on `{b}` | {r:.2f}:1 | {g} |")
