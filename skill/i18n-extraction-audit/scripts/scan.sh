#!/bin/sh
# Lite i18n scanner for rules R01-R05.
# Usage: scan.sh file...
# Prints findings as file:line: RULE message.
# Exit status: 0 no findings, 1 findings, 2 usage error.

if [ "$#" -eq 0 ]; then
  echo "usage: scan.sh file..." >&2
  exit 2
fi

for file in "$@"; do
  if [ ! -f "$file" ]; then
    echo "scan.sh: not a file: $file" >&2
    exit 2
  fi
done

script_dir=$(dirname "$0")
awk -f "$script_dir/scan.awk" "$@"
