#!/bin/sh
# Installs Setsuzoku with one unit of ours, three sentences, and switches it on. Nothing else in it is on.
set -e
words=/inputs/short-replies-setsuzoku
mkdir -p /work/setsuzoku/bin
cp /inputs/setsuzoku/setsuzoku /work/setsuzoku/bin/
setsuzoku unit add "$words/short-replies.toml" --from "$words/short-replies.txt"
setsuzoku switch short-replies.words on
setsuzoku setup --yes
setsuzoku list | grep -q '^1 of 1 functions are on'
