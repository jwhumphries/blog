#!/bin/sh
set -e

hugo mod npm pack
# Hugo rejects packages in bun's default isolated store.
bun install --linker hoisted
export PATH="$PWD/node_modules/.bin:$PATH"

exec hugo server --bind 0.0.0.0 --buildDrafts --disableFastRender --poll 700ms
