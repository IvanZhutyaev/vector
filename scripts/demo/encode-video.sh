#!/usr/bin/env bash
# Run from the repository root with a three-minute WebM from check-offline.py.
set -euo pipefail
input=${1:?Pass the path to the recorded WebM}
mkdir -p frontend/dist
ffmpeg -v warning -y -i "$input" -an -t 180 \
  -vf "fps=25,tpad=stop_mode=clone:stop_duration=2,pad=1366:856:0:0:color=0x0C1B46,subtitles=scripts/demo/captions.ru.srt:force_style='FontName=DejaVu Sans,FontSize=10,MarginV=9,Outline=0,Shadow=0'" \
  -c:v libx264 -preset fast -crf 20 -pix_fmt yuv420p -movflags +faststart frontend/dist/Vector.mp4
