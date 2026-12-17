#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
if [[ $(uname -sm) != 'Linux x86_64' ]]; then
  echo 'Use llama-server for your architecture. See docs/models.md.' >&2
  exit 1
fi
mode=${1:-legacy}
scripts/models/download-rag.sh "$mode"
if [[ ! -x tmp/llama/llama-server ]]; then
  mkdir -p tmp/llama
  curl -fLsS --retry 2 -o tmp/llama.tar.gz https://github.com/ggml-org/llama.cpp/releases/download/b13171/llama-b13171-bin-ubuntu-x64.tar.gz
  echo '9dfd06783e12d2d03db426fa77497f380acea847b8b3ce1c24b9d6b11b401e9b  tmp/llama.tar.gz' | sha256sum --check
  tar -xzf tmp/llama.tar.gz -C tmp/llama --strip-components=1
fi
export LD_LIBRARY_PATH="$PWD/tmp/llama:${LD_LIBRARY_PATH:-}"
if [[ $mode != legacy ]]; then
  preset=$(mktemp "$PWD/tmp/llama-models.XXXXXXXX")
  trap 'unlink "$preset"' EXIT
  for size in 2b 4b; do
    if [[ $mode == both || $mode == "$size" ]]; then
      printf '[qwen3.5-%s]\nmodel = %s/tmp/models/qwen3.5-%s.gguf\n' "$size" "$PWD" "$size" >> "$preset"
    fi
  done
  tmp/llama/llama-server --host 127.0.0.1 --port "${LLM_PORT:-58110}" --models-preset "$preset" \
    --models-max 1 --no-ui --reasoning off -np 1 -t "${LLM_THREADS:-4}" -c "${LLM_CONTEXT:-4096}" --log-disable
  exit
fi
exec tmp/llama/llama-server -m tmp/models/qwen.gguf --alias qwen2.5 --host 127.0.0.1 --port 58110 -c 8192 -t 4 -np 1 --no-webui --log-disable
