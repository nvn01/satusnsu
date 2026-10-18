#!/usr/bin/env sh
set -eu

env_file="$1"
key="$2"
value="$3"

case "$key" in
  BACKEND_VERSION|MAIN_PORTAL_VERSION|MAIN_PORTAL_WEB_VERSION|LAB_PANJANG_VERSION|LAB_PANJANG_WEB_VERSION|LAB_MASSA_VERSION|LAB_MASSA_WEB_VERSION|LAB_AKUSTIK_VIBRASI_VERSION|LAB_AKUSTIK_VIBRASI_WEB_VERSION|LAB_SUHU_VERSION|LAB_SUHU_WEB_VERSION|LAB_KIMIA_VERSION|LAB_KIMIA_WEB_VERSION|DATABASE_VERSION)
    ;;
  *)
    echo "Unsupported version key: $key" >&2
    exit 1
    ;;
esac

if ! printf '%s\n' "$value" | grep -Eq '^((oracle-)?[0-9]+\.[0-9]+\.[0-9]+|git-[0-9a-f]{40})$'; then
  echo "Invalid image version: $value" >&2
  exit 1
fi

temporary_file="${env_file}.tmp"
awk -v key="$key" -v value="$value" '
  BEGIN { updated = 0 }
  index($0, key "=") == 1 {
    print key "=" value
    updated = 1
    next
  }
  { print }
  END {
    if (!updated) {
      print key "=" value
    }
  }
' "$env_file" > "$temporary_file"
mv "$temporary_file" "$env_file"
