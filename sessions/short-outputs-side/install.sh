#!/bin/sh
# Installs Setsuzoku as a person does, with the three programs that shorten these commands, and switches their seven ways on.
set -e
sh /inputs/short-outputs-side/times.sh
parts=/work/setsuzoku/parts
mkdir -p /work/setsuzoku/bin "$parts"
cp /inputs/setsuzoku/setsuzoku /work/setsuzoku/bin/
for unit in lists changes blame; do
  cp /inputs/setsuzoku_"$unit"/* "$parts/setsuzoku-$unit-linux-x86_64"
  setsuzoku unit add "/inputs/setsuzoku/units/$unit.toml" --from "$parts/setsuzoku-$unit-linux-x86_64"
done
setsuzoku table use /inputs/setsuzoku/table.tsv
for way in lists.find lists.ls changes.diff changes.show blame.lines; do
  setsuzoku switch "$way" on
done
setsuzoku setup --yes
test -z "$(git status --short)"
