#!/bin/bash
# Integration test "backup": fresh stack, then go test -run '^TestBackup' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test backup
