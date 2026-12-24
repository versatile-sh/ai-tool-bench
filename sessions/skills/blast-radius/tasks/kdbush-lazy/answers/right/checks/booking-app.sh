set -e
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
export npm_config_cache="$dir/cache"
npm pack --offline --pack-destination "$dir" >/dev/null 2>&1
mkdir -p "$dir/node_modules"
tar -xzf "$dir"/kdbush-*.tgz -C "$dir/node_modules"
mv "$dir/node_modules/package" "$dir/node_modules/kdbush"
cd "$dir"
echo 'import KDBush from "kdbush"; new KDBush(0).finish()' >app.mjs
node app.mjs
