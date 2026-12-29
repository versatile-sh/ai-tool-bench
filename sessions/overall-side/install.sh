#!/bin/sh
# Installs Setsuzoku 0.3.0 with its public commands and switches on what sessions/overall/README.md names. The map is made
# before the clock starts, as for every session on a project but the first one. Setsuzoku checks the hash of every
# download itself, so each one gets the name of its address back.
set -e
units=/inputs/setsuzoku/units
parts=/work/setsuzoku/parts
mkdir -p /work/setsuzoku/bin "$parts"
cp /inputs/setsuzoku/setsuzoku /work/setsuzoku/bin/
sha256sum /inputs/wheel_*/* /inputs/ripgrep_archive/* | while read -r hash file; do
  url=$(grep -B1 "$hash" "$units/graphify.toml" | sed -n 's/^url = "\(.*\)"$/\1/p')
  ln -s "$file" "$parts/${url##*/}"
done
ln -s /inputs/html_to_markdown/* "$parts/html-to-markdown_Linux_x86_64.tar.gz"
setsuzoku table use /inputs/setsuzoku/table.tsv
setsuzoku unit add "$units/graphify.toml" --from "$parts"
setsuzoku unit add "$units/jq.toml" --from /inputs/jq/*
for unit in flavors lists changes search history paths joined status counts blame; do
  setsuzoku unit add "$units/$unit.toml" --from "$(echo /inputs/own_$unit/*)"
done
setsuzoku unit add "$units/html-to-markdown.toml" --from "$parts/html-to-markdown_Linux_x86_64.tar.gz"
setsuzoku unit add "$units/claude-short.toml"
setsuzoku unit add "$units/git-short.toml"
for way in claude-short.gentle graphify.what-breaks graphify.how-reaches flavors.json lists.find lists.ls changes.diff changes.show search.grep \
  search.git-grep search.rg history.log paths.ls-files joined.lines status.status counts.wc blame.lines \
  jq.json-compact git-short.status; do
  setsuzoku switch "$way" on
done
setsuzoku accept 'html-to-markdown.pasted-page: 12 of 568 link addresses and 8 of 1,002 paragraph starts are missing'
setsuzoku setup --yes
setsuzoku list >&2
sh /inputs/overall-side/hand-over.sh setsuzoku paste
if [ -z "$PASTED" ]; then
  setsuzoku map make "$SETSUZOKU_HOME"/units/graphify@*/unit.toml /work/repo
  test -f "$SETSUZOKU_HOME"/maps/graphify/*/map/graph.json
fi
test -z "$(git status --short)"
