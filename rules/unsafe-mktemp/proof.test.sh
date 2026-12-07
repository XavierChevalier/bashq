#!/usr/bin/env bash
# Proof of unsafe-mktemp: mktemp -u prints a free name and creates nothing,
# so another process can create that name first, a link to a file of yours,
# and the script then writes through it. mktemp without -u creates the file,
# for its owner only, and a link can no longer take its place.
#
# The other process is played by the reader of the script's output: it
# learns the name from the log line the script prints. A real attacker has
# to guess it or win a race; what is shown is that nothing stops it.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write build.sh <<'SH'
#!/usr/bin/env bash
tmp=$(mktemp -u)
echo "writing the token to ${tmp}"
sleep 0.5 # the build
echo "token=s3cret" >"${tmp}"
SH
)"
  FIXED="$(proof::write fixed/build.sh <<'SH'
#!/usr/bin/env bash
tmp=$(mktemp)
echo "writing the token to ${tmp}"
sleep 0.5 # the build
echo "token=s3cret" >"${tmp}"
SH
)"
  WORK="$(test::tmp_dir)"
  export TMPDIR="${WORK}/tmp"
  mkdir "${TMPDIR}"
  echo "mine" >"${WORK}/victim"
}

# _plant_link: reads the script's log line, then links the name it gives
# to the victim file, as another process would. Prints what ln said.
_plant_link() {
  local name
  read -r _ _ _ _ name
  ln -s "${WORK}/victim" "${name}" 2>&1 || true
}

test_bashq_reports_mktemp_u() {
  proof::reports unsafe-mktemp "${BAD}"
  assert "${STDOUT}" contains "build.sh:2:7 warning mktemp -u gives a name, not a file: another process can create it first"
  proof::silent unsafe-mktemp "${FIXED}"
  local spelling file
  for spelling in -du --dry-run '-p /tmp -u'; do
    # shellcheck disable=SC2016 # the $( ) is the script's
    file="$(printf 'x=$(mktemp %s)\n' "${spelling}" | proof::write other.sh)"
    proof::reports unsafe-mktemp "${file}"
  done
}

test_bashq_reports_every_spelling_of_one_file() {
  local file
  # shellcheck disable=SC2016 # the $( ) are the script's
  file="$(proof::write other.sh <<'SH'
#!/usr/bin/env bash
a=$(mktemp -du)
b=$(mktemp --dry-run)
c=$(mktemp -p /tmp -u)
SH
)"
  proof::reports unsafe-mktemp "${file}"
  assert "${STDOUT}" contains "other.sh:2:5 warning"
  assert "${STDOUT}" contains "other.sh:3:5 warning"
  assert "${STDOUT}" contains "other.sh:4:5 warning"
}

test_bashq_does_not_report_mktemp_or_mktemp_d() {
  local file
  # shellcheck disable=SC2016 # the $( ) are the script's
  file="$(printf 'a=$(mktemp)\nb=$(mktemp -d)\n' | proof::write ok.sh)"
  proof::silent unsafe-mktemp "${file}"
}

test_mktemp_u_prints_a_free_name_and_creates_nothing() {
  local name
  name="$(mktemp -u)"
  assert "${name}" starts_with "${TMPDIR}/"
  assert "${name}" !exists
}

test_another_process_can_create_the_name_first_and_the_script_writes_through_its_link() {
  local said
  said="$(bash "${BAD}" | _plant_link)"
  assert "${said}" empty # the link was made: the name was free
  assert "${WORK}/victim" has "token=s3cret"
  assert "${WORK}/victim" !has "mine"
}

test_mktemp_creates_the_file_so_the_link_is_refused() {
  local said
  said="$(bash "${FIXED}" | _plant_link)"
  # GNU ln says "File exists", uutils ln "Already exists".
  assert "${said}" contains "failed to create symbolic link"
  assert "${said}" matches '(File|Already) exists'
  assert "${WORK}/victim" has "mine"
  assert "${WORK}/victim" !has "token"
}

test_mktemp_creates_the_file_readable_by_you_only() {
  local file
  file="$(mktemp)"
  assert "${file}" is_file
  assert "$(stat -c %a "${file}")" == 600
}

test_mktemp_d_creates_a_directory_only_you_can_enter() {
  local dir
  dir="$(mktemp -d)"
  assert "${dir}" is_dir
  assert "$(stat -c %a "${dir}")" == 700
}
