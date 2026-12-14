#!/bin/bash
# Integration test "maintenance": fresh stack, then go test -run '^TestMaintenance' (see lib.sh).
# The tests restart the container once (docker compose restart) to check that
# the lock survives it, so they get the compose file.
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
export ARTEMIS_COMPOSE_FILE="${IT_COMPOSE_FILE}"
run_test maintenance
