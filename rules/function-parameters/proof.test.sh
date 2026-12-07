#!/usr/bin/env bash
# Proof of function-parameters: a function that reads $6 needs its callers
# to pass six arguments in order, with no name to say which is which; one
# left out shifts the others. The other cases check what the value counts.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _parameters <file>
#   Prints "<line> <function> <value>" for each function bashq reports with
#   max 1.
_parameters() {
  "${BASHQ}" check --shellcheck never --no-baseline --rule function-parameters \
    --max function-parameters=1 -- "$1" | sed -n 's/^[^:]*:\([0-9]*\) warning \(.*\) takes \([0-9]*\) positional.*/\1 \2 \3/p'
}

before_each() {
  cd "$(test::tmp_dir)"
  cat >lib.sh <<'SH'
#!/usr/bin/env bash
backup::run() {
  local src=$1 dest=$2 host=$3 user=$4 keep=$5 compress=$6 verbose=$7
  echo "src=${src} dest=${dest} host=${host} user=${user} keep=${keep} compress=${compress} verbose=${verbose}"
}
SH
  cat >fixed.sh <<'SH'
#!/usr/bin/env bash
backup::run() {
  local host=localhost user=root keep=7 compress=gzip verbose=false opt
  local OPTIND=1
  while getopts 'h:u:k:c:v' opt; do
    case ${opt} in
      h) host=${OPTARG} ;;
      u) user=${OPTARG} ;;
      k) keep=${OPTARG} ;;
      c) compress=${OPTARG} ;;
      v) verbose=true ;;
      *) return 2 ;;
    esac
  done
  shift $((OPTIND - 1))
  echo "src=$1 dest=$2 host=${host} user=${user} keep=${keep} compress=${compress} verbose=${verbose}"
}
SH
}

test_bashq_reports_7_parameters_and_not_the_fix() {
  proof::reports function-parameters lib.sh
  assert "${STDOUT}" contains "lib.sh:2 warning backup::run takes 7 positional parameters (max 5) [function-parameters]"
  proof::silent function-parameters fixed.sh
}

test_a_caller_that_leaves_one_out_shifts_the_others() {
  capture bash -c 'source lib.sh; backup::run /src /dest web1 admin 7 xz true'
  assert "${STDOUT}" == "src=/src dest=/dest host=web1 user=admin keep=7 compress=xz verbose=true"
  # The user left out: every value after it lands in the wrong parameter.
  capture bash -c 'source lib.sh; backup::run /src /dest web1 7 xz true'
  assert "${STDOUT}" == "src=/src dest=/dest host=web1 user=7 keep=xz compress=true verbose="
}

test_options_name_each_value() {
  capture bash -c 'source fixed.sh; backup::run -h web1 -c xz -v /src /dest'
  assert "${STDOUT}" == "src=/src dest=/dest host=web1 user=root keep=7 compress=xz verbose=true"
}

test_5_pass_and_6_are_reported() {
  printf 'f() {\n  echo "$5"\n}\n' >five.sh
  proof::silent function-parameters five.sh
  printf 'f() {\n  echo "${6}"\n}\n' >six.sh
  proof::reports function-parameters six.sh
  assert "${STDOUT}" contains "six.sh:1 warning f takes 6 positional parameters (max 5)"
}

test_the_value_is_the_highest_parameter_read() {
  cat >f.sh <<'SH'
specials() { echo "$0 $@ $* $# $2"; }
in_subst() { echo "$(echo "$7")"; }
outer() {
  echo "$3"
  inner() { echo "$9"; }
}
braced() { echo "${10}"; }
echo "$8"
SH
  assert "$(_parameters f.sh)" == $'1 specials 2\n2 in_subst 7\n3 outer 3\n5 inner 9\n7 braced 10'
}
