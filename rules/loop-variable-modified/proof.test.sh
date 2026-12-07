#!/usr/bin/env bash
# Proof of loop-variable-modified: an assignment to the variable of a for
# loop lasts until the next iteration, which overwrites it; after it, the
# body no longer works on the item. read, (( x++ )), a nested for and a
# local in the loop all assign it; a subshell does not.
source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

before_each() {
  BAD="$(proof::write backup.sh <<'SH'
#!/usr/bin/env bash
for f in a.txt b.txt; do
  f=${f%.txt}
  echo "item ${f}"
done
echo "after: ${f}"
SH
)"
  FIXED="$(proof::write fixed/backup.sh <<'SH'
#!/usr/bin/env bash
for f in a.txt b.txt; do
  name=${f%.txt}
  echo "item ${name} from ${f}"
done
SH
)"
  ALL="$(proof::write all.sh <<'SH'
#!/usr/bin/env bash
g() {
  for x in 1 2; do
    read -r x
    (( x++ ))
    for x in a; do :; done
    local x=0
  done
}
SH
)"
  NOT_REPORTED="$(proof::write kept.sh <<'SH'
#!/usr/bin/env bash
for f in a.txt b.txt; do
  ( f=x )
  name=$(f=y; echo "${f}")
  echo "${f} ${name}"
done
for ((i = 0; i < 3; i++)); do echo "${i}"; done
SH
)"
}

test_bashq_reports_the_assignment_to_the_loop_variable() {
  proof::reports loop-variable-modified "${BAD}"
  assert "${STDOUT}" contains "backup.sh:3:3 warning f is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]"
  proof::silent loop-variable-modified "${FIXED}"
}

test_bashq_reports_read_arithmetic_a_nested_for_and_a_local() {
  proof::reports loop-variable-modified "${ALL}"
  assert "$(grep -c '\[loop-variable-modified\]' <<<"${STDOUT}")" == 4
}

test_bashq_reports_each_assignment_on_the_name_it_assigns() {
  local place
  proof::reports loop-variable-modified "${ALL}"
  for place in 4:13 5:8 6:9 7:11; do
    assert "${STDOUT}" contains "all.sh:${place} warning x is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]"
  done
}

test_bashq_leaves_subshells_and_the_counter_of_a_c_style_loop() {
  proof::silent loop-variable-modified "${NOT_REPORTED}"
}

test_the_next_iteration_overwrites_the_assignment() {
  capture bash "${BAD}"
  assert "${STDOUT}" == $'item a\nitem b\nafter: b'
}

test_the_fix_keeps_the_item_for_the_whole_body() {
  capture bash "${FIXED}"
  assert "${STDOUT}" == $'item a from a.txt\nitem b from b.txt'
}

test_read_arithmetic_and_a_nested_for_change_the_item() {
  capture bash -c 'for x in 5; do read -r x <<<"line"; echo "$x"; done'
  assert "${STDOUT}" == "line"
  capture bash -c 'for x in 5; do (( x++ )); echo "$x"; done'
  assert "${STDOUT}" == "6"
  capture bash -c 'for x in 5; do for x in a b; do :; done; echo "$x"; done'
  assert "${STDOUT}" == "b"
}

test_a_local_in_the_loop_is_the_loop_variable_from_the_second_iteration() {
  capture bash -c 'g() { for f in a.txt b.txt; do local f=${f%.txt}; done; echo "in g: $f"; }; f=global; g; echo "global: $f"'
  # The first iteration wrote the global; the second, the local.
  assert "${STDOUT}" == $'in g: b\nglobal: a.txt'
}

test_a_bare_local_in_the_loop_empties_the_item_the_first_time() {
  capture bash -c 'g() { for f in a b; do local f; echo "[$f]"; done; }; g'
  assert "${STDOUT}" == $'[]\n[b]'
}

test_an_assignment_in_a_subshell_leaves_the_item() {
  capture bash "${NOT_REPORTED}"
  assert "${STDOUT}" == $'a.txt y\nb.txt y\n0\n1\n2'
}
