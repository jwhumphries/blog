#!/bin/sh
# Run by the official Hugo image's entrypoint: theme packages, then hugo.
set -e
hugo mod npm pack
npm install --no-audit --no-fund
exec hugo "$@"
