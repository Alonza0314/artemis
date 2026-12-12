#!/bin/bash
# Integration test "admin": fresh stack, then go test -run '^TestAdmin' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test admin
