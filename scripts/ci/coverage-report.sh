#!/usr/bin/env bash
# Combine statement counters from the same checkout. Keep unit and integration results independent.
set -euo pipefail
export LC_ALL=C
dir=$(cd "${1:?pass the directory containing unit.out, postgres.out and raw/}" && pwd)
cd "$(dirname "$0")/../../backend"
go tool covdata textfmt -i="$dir/raw" -o="$dir/api.out"
for cmd in api migrate; do
  if ! awk -v file="/cmd/$cmd/main.go:" 'index($1,file) && $3>0 {ok=1} END{exit !ok}' "$dir/api.out"; then
    echo "Missing coverage from $cmd" >&2
    exit 1
  fi
done
for profile in unit postgres api; do
  test "$(head -1 "$dir/$profile.out")" = 'mode: atomic'
  awk '$3>0 {ok=1} END{exit !ok}' "$dir/$profile.out"
done

# Unit tests cover ./... so their blocks define the denominator for both suites.
# Overlapping statements count once, even when both the API and a test execute them.
merge() {
  local include_unit=$1
  echo 'mode: atomic'
  awk -v include_unit="$include_unit" '
    FNR==1 {file++; next}
    file==1 {size[$1]=$2; hits[$1]=include_unit*$3; next}
    !($1 in size) || size[$1]!=$2 {print "Incompatible coverage block: " $1 > "/dev/stderr"; exit 1}
    {hits[$1]+=$3}
    END {for (key in size) print key, size[key], hits[key]}
  ' "$dir/unit.out" "$dir/postgres.out" "$dir/api.out" | sort
}
merge 0 > "$dir/integration.out"
merge 1 > "$dir/combined.out"

failed=0
report() {
  local name=$1 floor=$2 value
  go tool cover -func="$dir/$name.out" > "$dir/$name.txt"
  go tool cover -html="$dir/$name.out" -o "$dir/$name.html"
  value=$(awk '$1=="total:" {print $NF}' "$dir/$name.txt")
  printf '| %s | %s | %s%% |\n' "$name" "$value" "$floor" >> "$dir/summary.md"
  if ! awk -v value="$value" -v floor="$floor" 'BEGIN {exit !(value+0 >= floor)}'; then
    echo "$name coverage below $floor%" >&2
    failed=1
  fi
}
printf '## Go statement coverage\n\n| Suite | Coverage | Minimum |\n| --- | ---: | ---: |\n' > "$dir/summary.md"
report unit 19
report integration 53
report combined 58
cat "$dir/summary.md" | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
exit "$failed"
