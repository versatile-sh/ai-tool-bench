#!/bin/sh
# Installs Setsuzoku with the old or the new programs for find, ls, git diff and git show, and switches these four ways on.
# Both sides have the same Setsuzoku. Its descriptions name the new programs by their SHA-256, so the old side gets the old hash there.
set -e
sh /inputs/short-outputs-again-side/times.sh
form=$1
parts=/work/setsuzoku/parts
mkdir -p /work/setsuzoku/bin "$parts"
cp /inputs/setsuzoku/setsuzoku /work/setsuzoku/bin/
for unit in lists changes; do
  cp /inputs/"$unit"_"$form"/* "$parts/setsuzoku-$unit-linux-x86_64"
  hash=$(sha256sum "$parts/setsuzoku-$unit-linux-x86_64" | cut -d ' ' -f 1)
  sed "s/^hash = .*/hash = \"$hash\"/" "/inputs/setsuzoku/units/$unit.toml" >"$parts/$unit.toml"
  setsuzoku unit add "$parts/$unit.toml" --from "$parts/setsuzoku-$unit-linux-x86_64"
done
setsuzoku table use /inputs/setsuzoku/table.tsv
for way in lists.find lists.ls changes.diff changes.show; do
  setsuzoku switch "$way" on
done
setsuzoku setup --yes
test -z "$(git status --short)"
