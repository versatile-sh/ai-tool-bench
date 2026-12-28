#!/bin/sh
# Installs Setsuzoku with its own description of Graphify, switches two of its ways on, and makes the map before the
# clock starts. Setsuzoku checks the hash of every download itself, so each one gets the name of its address back.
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
setsuzoku switch graphify.what-breaks on
setsuzoku switch graphify.how-reaches on
setsuzoku setup --yes
setsuzoku map make "$SETSUZOKU_HOME"/units/graphify@*/unit.toml /work/repo
test -f "$SETSUZOKU_HOME"/maps/graphify/*/map/graph.json
test -z "$(git status --short)"
