#!/usr/bin/env bash
# Proof of getopts-optind: getopts keeps its place in the global OPTIND, so
# the next call of a function that runs it without local OPTIND starts where
# the last one stopped: it ignores its options, or takes its operands for
# options.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write lib/log.sh <<'SH'
log::say() {
  local opt newline=1
  while getopts 'n' opt; do
    case "${opt}" in
    n) newline=0 ;;
    *) return 2 ;;
    esac
  done
  shift $((OPTIND - 1))
  printf '%s' "$*" >&2
  ((newline == 0)) || printf '\n' >&2
}
SH
)"
  FIXED="$(proof::write fixed/lib/log.sh <<'SH'
log::say() {
  local OPTIND opt newline=1
  while getopts 'n' opt; do
    case "${opt}" in
    n) newline=0 ;;
    *) return 2 ;;
    esac
  done
  shift $((OPTIND - 1))
  printf '%s' "$*" >&2
  ((newline == 0)) || printf '\n' >&2
}
SH
)"
}

test_bashq_reports_getopts_without_local_optind() {
  proof::reports getopts-optind "${BAD}"
  assert "${STDOUT}" contains "getopts in log::say without local OPTIND"
  proof::silent getopts-optind "${FIXED}"
}

test_the_second_call_ignores_its_option() {
  capture bash -c 'source "$1"; log::say -n hello; log::say -n world; echo "|" >&2' _ "${BAD}"
  assert "${STATUS}" == 0
  assert "${STDERR}" == $'helloworld\n|' # the second -n is not seen
}

test_the_local_optind_parses_every_call() {
  capture bash -c 'source "$1"; log::say -n hello; log::say -n world; echo "|" >&2' _ "${FIXED}"
  assert "${STDERR}" == "helloworld|" # no newline from either call
}

test_the_next_call_takes_an_operand_after_it_for_an_option() {
  capture bash -c '
    f() {
      local opt
      while getopts "ab" opt; do echo "option -$opt"; done
    }
    f -a file
    echo "--- f file -b"
    f file -b'
  assert "${STDOUT}" == $'option -a\n--- f file -b\noption -b'
}

test_the_callers_optind_comes_back_when_the_function_returns() {
  capture bash -c '
    f() { local OPTIND opt; while getopts "v" opt; do :; done; echo "inside: $OPTIND"; }
    OPTIND=5
    f -v x
    echo "after: $OPTIND"'
  assert "${STDOUT}" == $'inside: 2\nafter: 5'
}

test_a_return_before_the_reset_leaves_optind_moved() {
  capture bash -c '
    f() {
      local opt
      while getopts "v" opt; do
        case $opt in v) return 0 ;; esac
      done
      OPTIND=1
    }
    f -v
    echo "OPTIND=$OPTIND"'
  assert "${STDOUT}" == "OPTIND=2"
}

test_a_function_whose_body_is_a_subshell_parses_every_call() {
  local file
  file="$(proof::write sub.sh <<'SH'
#!/usr/bin/env bash
f() (
  while getopts 'v' opt; do echo "option -$opt"; done
)
f -v
f -v
SH
)"
  proof::silent getopts-optind "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == $'option -v\noption -v'
}

test_a_parser_with_its_own_local_optind_hides_it_from_its_caller() {
  local file
  file="$(proof::write parse.sh <<'SH'
#!/usr/bin/env bash
parse_own() {
  local OPTIND opt
  while getopts 'v' opt; do :; done
}
parse_shared() {
  local opt
  while getopts 'v' opt; do :; done
}
own() {
  local OPTIND
  parse_own "$@"
  shift $((OPTIND - 1))
  echo "parse_own: \$1=$1"
}
shared() {
  local OPTIND
  parse_shared "$@"
  shift $((OPTIND - 1))
  echo "parse_shared: \$1=$1"
}
own -v file
shared -v file
SH
)"
  proof::silent getopts-optind "${file}"
  capture bash "${file}"
  assert "${STDOUT}" == $'parse_own: $1=-v\nparse_shared: $1=file'
  assert "${STDERR}" contains "shift" # own's OPTIND is still empty: shift -1 fails
}
