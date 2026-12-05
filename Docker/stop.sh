#!/bin/bash
# add -v to also wipe the databases
cd "$(dirname "$0")" && docker compose down "$@"
