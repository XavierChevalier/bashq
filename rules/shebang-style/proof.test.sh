#!/usr/bin/env bash
# Proof of shebang-style: #!/bin/bash and #!/usr/bin/env bash run the same
# shell in different ways (a fixed path, or the first bash on the PATH), and
# an option or env -S does not change the shell. Which way a project uses is
# a convention: the cases check the count and the message the docs show.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

# _put <path>: writes standard input to <path>, under the current directory.
_put() {
  mkdir -p "$(dirname "$1")"
  cat >"$1"
}

before_each() {
  cd "$(test::tmp_dir)"
  local i
  for i in $(seq 1 12); do
    printf '#!/usr/bin/env bash\necho "tool %s"\n' "${i}" | _put "tools/tool${i}"
  done
  _put tools/gc <<'SH'
#!/bin/bash
echo "$BASH"
SH
  _put fixed/gc <<'SH'
#!/usr/bin/env bash
echo "$BASH"
SH
  chmod +x tools/* fixed/gc
}

test_bashq_reports_the_odd_shebang() {
  proof::reports shebang-style tools
  assert "${STDOUT}" contains "tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (12 of 13): use one [shebang-style]"
  mv fixed/gc tools/gc
  proof::silent shebang-style tools
}

test_bashq_counts_the_scripts_that_run_the_same_shell() {
  mkdir page
  printf '#!/usr/bin/env bash\necho "$BASH"\n' >page/build
  printf '#!/usr/bin/env bash\necho "$BASH"\n' >page/test
  printf '#!/bin/bash\necho "$BASH"\n' >page/gc
  proof::reports shebang-style page
  assert "${STDOUT}" contains "page/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (2 of 3): use one [shebang-style]"
  printf '#!/bin/bash -e\necho "$BASH $-"\n' >page/gc
  proof::reports shebang-style page
  assert "${STDOUT}" contains "page/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (2 of 3): use one [shebang-style]"
}

test_bashq_ignores_the_options() {
  printf '#!/bin/bash -e\n' >tools/gc
  proof::reports shebang-style tools
  assert "${STDOUT}" contains "#!/bin/bash runs bash"
  printf '#!/usr/bin/env -S bash -e\n' >tools/gc
  proof::silent shebang-style tools
  printf '#!/usr/bin/env -S LC_ALL=C bash\n' >tools/gc
  proof::silent shebang-style tools
}

test_bashq_reads_env_assignments_as_env() {
  printf '#!/usr/bin/env LC_ALL=C bash\n' >tools/gc.sh
  rm tools/gc
  proof::silent shebang-style tools
}

test_bashq_compares_other_shells_apart() {
  printf '#!/bin/sh\necho sh\n' >tools/gc
  proof::silent shebang-style tools
}

test_bashq_keeps_the_first_style_on_a_tie() {
  mkdir tie
  printf '#!/bin/bash\n' >tie/a
  printf '#!/usr/bin/env bash\n' >tie/b
  proof::reports shebang-style tie
  assert "${STDOUT}" contains "tie/b:1 note #!/usr/bin/env bash runs bash, the other bash scripts use #!/bin/bash (1 of 2)"
  assert "${STDOUT}" !contains "tie/a:"
}

test_bashq_does_not_check_libraries() {
  printf '# Helpers: source this file.\nf() { :; }\n' >tools/lib.sh
  printf '#!/usr/bin/env bash\n' >tools/gc
  proof::silent shebang-style tools
  # The library does not count: 1 of 2 scripts, not of 3 files.
  printf '#!/usr/bin/env bash\n' >tools/build
  printf '#!/bin/bash\n' >tools/gc
  proof::reports shebang-style tools/build tools/gc tools/lib.sh
  assert "${STDOUT}" contains "tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (1 of 2): use one [shebang-style]"
}

test_both_shebangs_run_bash() {
  capture ./tools/gc
  assert "${STDOUT}" == /bin/bash
  capture ./fixed/gc
  assert "${STDOUT}" ends_with /bash
}

test_env_bash_runs_the_first_bash_on_the_path() {
  mkdir other
  ln -s "$(command -v bash)" other/bash
  PATH="${PWD}/other:${PATH}" capture ./fixed/gc
  assert "${STDOUT}" == "${PWD}/other/bash"
  PATH="${PWD}/other:${PATH}" capture ./tools/gc
  assert "${STDOUT}" == /bin/bash
}

test_an_option_in_the_shebang_runs_the_same_bash() {
  printf '#!/bin/bash -e\necho "$BASH $-"\n' >tools/gc
  capture ./tools/gc
  assert "${STDOUT}" matches '^/bin/bash .*e'
  printf '#!/usr/bin/env -S bash -e\necho "$BASH $-"\n' >tools/gc
  capture ./tools/gc
  assert "${STDOUT}" matches '^/.*bash .*e'
}

test_env_s_runs_the_first_bash_on_the_path_with_its_options() {
  mkdir other
  ln -s "$(command -v bash)" other/bash
  printf '#!/usr/bin/env -S bash -e\necho "$BASH $-"\n' >tools/gc
  PATH="${PWD}/other:${PATH}" capture ./tools/gc
  assert "${STATUS}" == 0
  assert "${STDOUT}" matches "^${PWD}/other/bash .*e"
  printf '#!/usr/bin/env -S LC_ALL=C bash\necho "$BASH $LC_ALL"\n' >tools/gc
  PATH="${PWD}/other:${PATH}" capture ./tools/gc
  assert "${STATUS}" == 0
  assert "${STDOUT}" == "${PWD}/other/bash C"
}
