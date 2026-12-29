#!/bin/sh
# Installs Setsuzoku with the four programs of this test and switches their ways on. Their hashes stand in its descriptions.
set -e
sh /inputs/new-forms-side/times.sh
before=$(git status --short)
mkdir -p /work/setsuzoku/bin
cp /inputs/setsuzoku/setsuzoku /work/setsuzoku/bin/
for unit in search history paths joined; do
  setsuzoku unit add "/inputs/setsuzoku/units/$unit.toml" --from "/inputs/$unit/setsuzoku-$unit-linux-x86_64"
done
setsuzoku table use /inputs/setsuzoku/table.tsv
for way in search.grep search.git-grep search.rg history.log paths.ls-files joined.lines; do
  setsuzoku switch "$way" on
done
setsuzoku setup --yes
test "$before" = "$(git status --short)"
