"""Build the self-contained Vue demo for file:// or GitHub Pages."""
import argparse
import base64
from dataclasses import asdict
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
from zipfile import ZipFile, ZIP_DEFLATED, ZipInfo

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--pages", action="store_true", help="Write frontend/dist/pages/index.html instead of the ZIP")
args = parser.parse_args()

root = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(root / "ai"))
from app.core.scenarios import SCENARIOS

frontend = root / "frontend"
catalog = json.dumps([asdict(s) for s in SCENARIOS], ensure_ascii=False)
subprocess.run(["node_modules/.bin/vite", "build", "--config", "vite.pitch.config.ts"],
               cwd=frontend, env=dict(os.environ, PITCH_CATALOG=catalog), check=True)
dist = frontend / "dist/pitch"
html = (dist / "pitch.html").read_text()


def inline(match):
    path = (dist / match[1]).resolve()
    if not path.is_relative_to(dist):
        raise ValueError(path)
    data = path.read_text()
    if path.suffix == ".css":
        return "<style>" + data + "</style>"
    return '<script type="module">' + data.replace("</script", r"<\/script") + "</script>"


for pattern in (r'<script [^>]*src="/(assets/[^"]+\.js)"[^>]*></script>',
                r'<link [^>]*href="/(assets/[^"]+\.css)"[^>]*>'):
    html, count = re.subn(pattern, inline, html)
    if count != 1:
        raise RuntimeError(f"Expected a single entry for {pattern}, got {count}")

# Keep both notices with the code and embedded fonts even after extracting the HTML.
for name, path in [("manrope", frontend / "public/Manrope-LICENSE.txt"), ("vector", root / "LICENSE")]:
    notice = path.read_text(encoding="utf-8")
    if "</script" in notice.lower() or html.count("</head>") != 1:
        raise RuntimeError(f"Cannot embed {name} license")
    html = html.replace("</head>", f'<script type="text/plain" id="{name}-license">{notice}</script></head>')

# Allow this exact module only. Vue updates individual style properties at runtime.
script, = re.findall(r'<script type="module">(.*?)</script>', html, re.DOTALL)
digest = base64.b64encode(hashlib.sha256(script.encode()).digest()).decode()
html = html.replace("script-src 'unsafe-inline'", f"script-src 'sha256-{digest}'")
if "connect-src 'none'" not in html or f"script-src 'sha256-{digest}'" not in html:
    raise RuntimeError("Missing portable demo CSP")

if args.pages:
    target = frontend / "dist/pages/index.html"
    target.parent.mkdir(exist_ok=True)
    target.write_bytes(html.encode())
    print(target)
    sys.exit(0)

target = root / "hackathon/Vector-offline.zip"
target.parent.mkdir(exist_ok=True)
with ZipFile(target, "w") as archive:
    archive.writestr(ZipInfo("Vector.html"), html.encode(), compress_type=ZIP_DEFLATED)
print(target)
