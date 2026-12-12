#!/bin/bash

########################################################
# Integration tests: run the Go tests in gotest/ against the docker image.
#
# Usage:
#   ./test.sh build                 build the image under test (alonza0314/artemis:test)
#   ./test.sh all                   run every test
#   ./test.sh <name> [<name>...]    run the given tests (see ./test.sh list)
#   ./test.sh build all             build, then run every test
#   ./test.sh list                  list the available tests
#
# Each test is scripts/<name>.sh: a fresh stack from docker-compose.yaml,
# then the Go tests named Test<Name>... in gotest/. CI calls those scripts
# directly.
#
# Environment: ARTEMIS_IMAGE, ARTEMIS_TEST_PORT, GO_TEST_FLAGS (see scripts/lib.sh)
########################################################

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "${SCRIPT_DIR}")"
TESTS_DIR="${SCRIPT_DIR}/scripts"

usage() {
    sed -n '4,17p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

list_tests() {
    for script in "${TESTS_DIR}"/*.sh; do
        name="$(basename "${script}" .sh)"
        [ "${name}" = "lib" ] && continue
        echo "${name}"
    done
}

build_image() {
    echo "[integration-test] building alonza0314/artemis:test"
    "${REPO_ROOT}/docker/build_image.sh" test
}

main() {
    if [ $# -eq 0 ]; then
        usage
        return 1
    fi

    case "$1" in
        -h|--help|help)
            usage
            return 0
            ;;
        list)
            list_tests
            return 0
            ;;
        build)
            build_image || return 1
            shift
            [ $# -eq 0 ] && return 0
            ;;
    esac

    local tests=()
    if [ "$1" = "all" ]; then
        mapfile -t tests < <(list_tests)
    else
        tests=("$@")
    fi

    # check every name before running anything
    for name in "${tests[@]}"; do
        if [ "${name}" = "lib" ] || [ ! -f "${TESTS_DIR}/${name}.sh" ]; then
            echo "[integration-test] unknown test: ${name}"
            echo "available tests:"
            list_tests | sed 's/^/  /'
            return 1
        fi
    done

    local passed=() failed=()
    for name in "${tests[@]}"; do
        if bash "${TESTS_DIR}/${name}.sh"; then
            passed+=("${name}")
        else
            failed+=("${name}")
        fi
    done

    echo
    echo "[integration-test] summary: ${#passed[@]} passed, ${#failed[@]} failed"
    for name in "${passed[@]}"; do echo "  PASS  ${name}"; done
    for name in "${failed[@]}"; do echo "  FAIL  ${name}"; done

    [ ${#failed[@]} -eq 0 ]
}

main "$@"
