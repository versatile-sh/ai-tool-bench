#!/bin/sh
# Installs Serena as its documents say for Claude Code, from pinned files, and indexes the project before the clock starts.
# Serena would download language servers by itself at first use. A session has no network for that, so they are put there here.
set -e
from=/inputs/graphify-serena
home=/work/serena
mkdir -p "$home/uv" "$home/rust"
while read -r input file; do
  mkdir -p "$home/parts/$(dirname "$file")"
  ln -s "/inputs/$input/$input" "$home/parts/$file"
done <"$from/parts.txt"

unzip -qo "$home"/parts/wheels/uv-*.whl -d "$home/uv/wheel"
mv "$home"/uv/wheel/uv-*.data/scripts "$home/uv/bin"
chmod 755 "$home"/uv/bin/*

for part in rustc cargo rust_std rust_analyzer rust_src; do
  cp -rsf /inputs/serena_$part/*/*/. "$home/rust/"
done
for file in "$home"/rust/bin/* "$home"/rust/lib/*.so "$home"/rust/libexec/*; do
  if [ -L "$file" ]; then cp --remove-destination "$(readlink -f "$file")" "$file"; fi
done

if [ -n "$(git ls-files '*.go')" ]; then
  # Go asks a proxy which versions exist. The answer changes with every release, so it is written here, not downloaded.
  echo v0.25.0 >"$home/parts/proxy/golang.org/x/tools/gopls/@v/list"
  GOPROXY="file://$home/parts/proxy" GOSUMDB=off GOFLAGS=-modcacherw GOMODCACHE="$home/build/mod" \
    GOCACHE="$home/build/cache" GOBIN="$home/bin" go install golang.org/x/tools/gopls@v0.25.0
fi

# The home folder of a session does not let a program run in it, so the language servers stand beside the other files.
mkdir -p "$home/language_servers" "$HOME/.serena"
ln -s "$home/language_servers" "$HOME/.serena/language_servers"

uv tool install -q -p 3.13 serena-agent
serena init
serena setup claude-code
serena download-ls-dependencies python
node "$from/hooks.js"

ts="$HOME/.serena/language_servers/static/TypeScriptLanguageServer/ts-lsp"
mkdir -p "$ts"
npm install --offline --no-audit --no-fund --prefix "$ts" "$home/parts/npm/typescript-5.9.3.tgz" "$home/parts/npm/typescript-language-server-5.1.3.tgz"

# A person presses Enter at each question, which takes the answer that Serena proposes.
yes '' | serena project index
git add -A
git diff --cached --quiet || git commit -q -m "Add notes for the assistant"
