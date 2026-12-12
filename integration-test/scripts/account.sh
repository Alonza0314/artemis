#!/bin/bash
# Integration test "account": fresh stack, then go test -run '^TestAccount' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test account
