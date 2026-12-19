#!/bin/bash
# Integration test "proxy": fresh stack, then go test -run '^TestProxy' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test proxy
