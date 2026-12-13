#!/bin/bash
# Integration test "mcp": fresh stack, then go test -run '^TestMcp' (see lib.sh).
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
run_test mcp
