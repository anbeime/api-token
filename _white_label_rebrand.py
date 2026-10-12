#!/usr/bin/env python3
"""
TOPGO 白标前端批量替换脚本（一次性）
- 把前端可见品牌名 Sub2API / sub2api -> TOPGO Gateway / topgo-gateway
- 保护项（不改）：sub2api-admin(WebSocket 子协议)、sub2api_locale / sub2api_login_agreement_consent(localStorage key)、tls.sub2api.org(功能性外链)
- GitHub 仓库链接指向自己的 fork：anbeime/api-token
- 同时生成 TOPGO logo 覆盖 frontend/public/logo.png（原图备份为 logo.sub2api-orig.png）
运行：managed python 3.13.12
"""
import pathlib, re, shutil

ROOT = pathlib.Path(r"C:/D/sub2api-main/frontend/src")
EXTS = {".ts", ".tsx", ".vue", ".js", ".mjs", ".md"}

files = [p for p in ROOT.rglob("*")
         if p.suffix in EXTS and "node_modules" not in p.parts]

# ---- 特定小写替换（顺序重要，先替换带连字符/特定串，避免被孤立替换误伤）----
SPECIFIC = [
    ("https://github.com/Wei-Shaw/sub2api", "https://github.com/anbeime/api-token"),
    ("sub2api-account-", "topgo-gateway-account-"),
    ("sub2api-proxy-",  "topgo-gateway-proxy-"),
    ("sub2api-backups", "topgo-gateway-backups"),
    ("sub2api 实例",    "TOPGO Gateway 实例"),
    ("sub2api instance","TOPGO Gateway instance"),
    ("sub2apipay",      "topgopay"),
    ("dbname: 'sub2api'", "dbname: 'topgo_gateway'"),
    ('placeholder="sub2api"', 'placeholder="topgo-gateway"'),
]
UPPER_FROM, UPPER_TO = "Sub2API", "TOPGO Gateway"
# 孤立小写 sub2api -> topgo-gateway（负向断言保护 admin/locale/login_agreement）
ISO = re.compile(r"(?<![\w-])sub2api(?![\w-])")

TLS_URL = "https://tls.sub2api.org"
TLS_PH  = "__TLS_KEEP__"

changed = []
for p in files:
    text = p.read_text(encoding="utf-8")
    orig = text
    text = text.replace(TLS_URL, TLS_PH)          # 保护 TLS 外链
    for a, b in SPECIFIC:
        text = text.replace(a, b)
    text = text.replace(UPPER_FROM, UPPER_TO)     # 大写展示名全局替换（含测试断言）
    text = ISO.sub("topgo-gateway", text)         # 孤立小写 -> 标识符
    text = text.replace(TLS_PH, TLS_URL)          # 还原 TLS 外链
    if text != orig:
        p.write_text(text, encoding="utf-8")
        n = text.count("TOPGO Gateway") + text.count("topgo-gateway")
        changed.append((str(p), n))

print(f"== 改动文件数: {len(changed)} ==")
for f, n in changed:
    print(f"  [{n}] {f}")

# ---------- 生成 TOPGO logo ----------
from PIL import Image, ImageDraw, ImageFont
S = 512
OUT = pathlib.Path(r"C:/D/sub2api-main/frontend/public/logo.png")
BAK = pathlib.Path(r"C:/D/sub2api-main/frontend/public/logo.sub2api-orig.png")
if OUT.exists() and not BAK.exists():
    shutil.copy(OUT, BAK)
    print("已备份原 logo ->", BAK)

img = Image.new("RGBA", (S, S), (11, 27, 51, 255))  # 知易深蓝 #0B1B33
d = ImageDraw.Draw(img)
def load_font(size):
    for fp in [r"C:/Windows/Fonts/arial.ttf", r"C:/Windows/Fonts/seguiemj.ttf"]:
        try:
            return ImageFont.truetype(fp, size)
        except Exception:
            pass
    return ImageFont.load_default()

# TOPGO 主字（金色 #E0B84C）
f1 = load_font(150)
t1 = "TOPGO"
b1 = d.textbbox((0, 0), t1, font=f1)
w1 = b1[2] - b1[0]; h1 = b1[3] - b1[1]
x1 = (S - w1) / 2 - b1[0]
y1 = (S - h1) / 2 - b1[1] - 36
d.text((x1, y1), t1, font=f1, fill=(224, 184, 76, 255))

# GATEWAY 副字（浅灰蓝）
f2 = load_font(52)
t2 = "GATEWAY"
b2 = d.textbbox((0, 0), t2, font=f2)
w2 = b2[2] - b2[0]; h2 = b2[3] - b2[1]
x2 = (S - w2) / 2 - b2[0]
y2 = y1 + h1 + 18
d.text((x2, y2), t2, font=f2, fill=(206, 214, 230, 255))

img.convert("RGB").save(OUT)
print("已生成 TOPGO logo ->", OUT)
