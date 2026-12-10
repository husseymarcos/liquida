#!/bin/sh
set -e

mkdir -p storage/app/public storage/app/private storage/framework/sessions storage/logs

# Only the web process migrates, before it starts serving. Workers and the
# scheduler skip this and pick up the migrated schema.
if [ "$1" = "./liquida" ] && [ "$2" = "serve" ]; then
  ./liquida migrate --force
fi

exec "$@"
