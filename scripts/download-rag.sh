#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p tmp/models
cd tmp/models
fetch() {
  if [[ -f $1 ]] && echo "$5  $1" | sha256sum --check --status; then return; fi
  curl -fLsS --retry 2 -o "$1.part" "https://huggingface.co/$2/resolve/$3/$4"
  echo "$5  $1.part" | sha256sum --check
  mv "$1.part" "$1"
}
fetch tokenizer.json Xenova/multilingual-e5-small 761b726dd34fb83930e26aab4e9ac3899aa1fa78 tokenizer.json 0b44a9d7b51c3c62626640cda0e2c2f70fdacdc25bbbd68038369d14ebdf4c39
fetch model.onnx Xenova/multilingual-e5-small 761b726dd34fb83930e26aab4e9ac3899aa1fa78 onnx/model_quantized.onnx f80102d3f2a1229f387d3c81909990d8945513e347b0eab049f7de3c6f98c193
if [[ ${1:-} == --encoder-only ]]; then exit 0; fi
fetch qwen.gguf Qwen/Qwen2.5-1.5B-Instruct-GGUF 91cad51170dc346986eccefdc2dd33a9da36ead9 qwen2.5-1.5b-instruct-q4_k_m.gguf 6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e
