#!/bin/sh
# Installs Setsuzoku as a person does: its own description of Graphify, the table of the release, and the setup. No map
# is made here; the first question of a session starts it. Setsuzoku checks the hash of every download itself, so each
# one gets the name of its address back.
set -e
unit=/inputs/setsuzoku/units/graphify.toml
parts=/work/setsuzoku/parts
mkdir -p /work/setsuzoku/bin "$parts"
cp /inputs/setsuzoku/setsuzoku /work/setsuzoku/bin/
sha256sum /inputs/wheel_*/* /inputs/ripgrep_archive/* | while read -r hash file; do
  url=$(grep -B1 "$hash" "$unit" | sed -n 's/^url = "\(.*\)"$/\1/p')
  ln -s "$file" "$parts/${url##*/}"
done
setsuzoku unit add "$unit" --from "$parts"
setsuzoku table use /inputs/setsuzoku/table.tsv
setsuzoku setup --yes
test -z "$(git status --short)"
