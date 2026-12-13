#!/usr/bin/env sh
dlv --headless --listen=:2346 --api-version=2 exec "$@"
