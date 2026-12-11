#!/bin/sh
set -e

mkdir -p storage/app/public storage/app/private storage/framework/sessions storage/logs

if [ "$1" = "./liquida" ] && [ "$2" = "serve" ]; then
  ./liquida migrate --force
fi

exec "$@"
