#!/usr/bin/env bash
# Throwaway S3 spike (A-13), deleted in C-02. Run inside the yt-dlp container on the internal network.
# Input: docs/research/s3-urls.txt, one "<label> <url>" per line, label one of
# instagram-reel instagram-photo tiktok youtube linkedin x reddit. Lines starting with # are skipped.
# Output: TSV on stdout and $OUT: label, url, step, exit, seconds, first error line.
set -u
URLS=${1:-docs/research/s3-urls.txt}
OUT=${OUT:-s3-results.tsv}
PROXY=${PROXY:-http://egress-proxy:4750}

extractor() {
  case "$1" in
    instagram-*) echo instagram ;;
    x) echo twitter ;;
    *) echo "$1" ;;
  esac
}

run() {
  local label=$1 url=$2 step=$3
  shift 3
  local start=$SECONDS err code
  err=$(yt-dlp --proxy "$PROXY" --use-extractors "$(extractor "$label")" "$@" "$url" 2>&1 >/dev/null)
  code=$?
  printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$label" "$url" "$step" "$code" "$((SECONDS - start))" \
    "$(printf '%s' "$err" | grep -m1 -i 'error' | tr '\t' ' ')" | tee -a "$OUT"
}

while read -r label url; do
  case "$label" in '' | '#'*) continue ;; esac
  run "$label" "$url" metadata --skip-download --dump-json
  case "$label" in
    instagram-photo | linkedin | x | reddit) ;;
    *) run "$label" "$url" audio -f bestaudio -o /dev/null ;;
  esac
  case "$label" in instagram-*) sleep $((20 + RANDOM % 26)) ;; esac
done <"$URLS"

echo "per label: ok/total"
awk -F'\t' '{t[$1" "$3]++; if ($4==0) o[$1" "$3]++} END {for (k in t) printf "%s %d/%d\n", k, o[k], t[k]}' "$OUT" | sort
