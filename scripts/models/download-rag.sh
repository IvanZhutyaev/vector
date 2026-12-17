#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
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
case "${1:-legacy}" in
  2b|4b|both)
    if [[ $1 != 4b ]]; then
      fetch qwen3.5-2b.gguf unsloth/Qwen3.5-2B-GGUF f6d5376be1edb4d416d56da11e5397a961aca8ae Qwen3.5-2B-Q4_K_M.gguf aaf42c8b7c3cab2bf3d69c355048d4a0ee9973d48f16c731c0520ee914699223
    fi
    if [[ $1 != 2b ]]; then
      fetch qwen3.5-4b.gguf unsloth/Qwen3.5-4B-GGUF e87f176479d0855a907a41277aca2f8ee7a09523 Qwen3.5-4B-Q4_K_M.gguf 00fe7986ff5f6b463e62455821146049db6f9313603938a70800d1fb69ef11a4
    fi
    exit 0 ;;
  legacy) ;;
  *) echo "Use 2b, 4b, both, legacy or --encoder-only" >&2; exit 2 ;;
esac
fetch qwen.gguf Qwen/Qwen2.5-1.5B-Instruct-GGUF 91cad51170dc346986eccefdc2dd33a9da36ead9 qwen2.5-1.5b-instruct-q4_k_m.gguf 6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e
