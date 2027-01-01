#!/usr/bin/env bash
set -euo pipefail

engine=$(command -v "${1:?Pass terraform or tofu}")
examples=$(cd "$(dirname "$0")/../examples" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir -p "$work/home/.ssh" "$work/plugins"
ssh-keygen -q -t ed25519 -N '' -f "$work/home/.ssh/id_ed25519"
rm "$work/home/.ssh/id_ed25519"

for root in "$examples"/*/; do
    name=$(basename "$root")
    mkdir "$work/$name"
    cp "$root"*.tf "$work/$name/"
    (
        cd "$work/$name"
        export_args=(HOME="$work/home" PATH="$PATH" TF_PLUGIN_CACHE_DIR="$work/plugins" TF_IN_AUTOMATION=1 CHECKPOINT_DISABLE=1)
        printf '\nValidating %s\n' "$name"
        env -i "${export_args[@]}" "$engine" init -backend=false -input=false -no-color
        env -i "${export_args[@]}" "$engine" validate -no-color
    )
done
