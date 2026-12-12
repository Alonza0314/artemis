#!/bin/bash
# Integration test "smoke": fresh stack, then go test -run '^TestSmoke' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test smoke
