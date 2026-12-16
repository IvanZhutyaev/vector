"""Build the file:// demo from the Vue app and the AI Core public demo catalog."""
from dataclasses import asdict
import json
import os
from pathlib import Path
import re
import subprocess
import sys
from zipfile import ZipFile, ZIP_DEFLATED, ZipInfo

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

# Keep the font notice with the embedded WOFF2 even after extracting the HTML.
notice = (frontend / "public/Manrope-LICENSE.txt").read_text(encoding="utf-8")
if "</script" in notice.lower() or html.count("</head>") != 1:
    raise RuntimeError("Cannot embed Manrope license")
html = html.replace("</head>", f'<script type="text/plain" id="manrope-license">{notice}</script></head>')

target = root / "hackathon/Vector-offline.zip"
target.parent.mkdir(exist_ok=True)
with ZipFile(target, "w") as archive:
    archive.writestr(ZipInfo("Vector.html"), html.encode(), compress_type=ZIP_DEFLATED)
print(target)
