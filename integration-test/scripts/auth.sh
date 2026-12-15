#!/bin/bash
# Integration test "auth": fresh stack, then go test -run '^TestAuth' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test auth
