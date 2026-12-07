[Documentation](../../docs/README.md) › [Rules](../README.md) › `unbounded-loop`

# unbounded-loop

| Reports | Default |
| --- | --- |
| a loop has no upper bound: while true, while : | on |

## Why is this an issue?

A `while` or `until` loop whose condition is a constant never ends through
its condition: only a `break`, a `return` or an `exit` inside gets out. A
loop that waits for a service, polls a job or retries a download then waits
for ever the day the service does not come back, and the deploy hangs
instead of failing with a message.
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)
puts a limit on everything for that reason.

### Noncompliant code example

<!--
The service: `$DOWN` is a port of 127.0.0.1 that nothing listens on, `$UP`
a local HTTP server. `sleeps` counts the pauses of a stand-in `sleep`, so
that the tries take no time.

```bash run requires=python3,curl
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
DOWN="http://127.0.0.1:$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')/"
cat >server.py <<'PY'
import http.server, os
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header("Content-Length", "0")
        self.end_headers()
    def log_message(self, *a): pass
s = http.server.HTTPServer(("127.0.0.1", 0), H)
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()
PY
python3 server.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
UP="http://127.0.0.1:$(<port)/"
sleep() { echo "$*" >>sleeps; }
export -f sleep
```
-->

```bash file=deploy.sh
#!/usr/bin/env bash
wait_up() {
  local url="$1"
  while true; do
    curl -fs -o /dev/null "$url" && break
    sleep 2
  done
  echo "up: $url"
}
wait_up "$1"
```

While the service is down, the script never ends: `timeout` kills it after
one second (124), and it had tried more than 30 times by then.

```console requires=python3,curl,timeout
$ bashq check --rule unbounded-loop deploy.sh
deploy.sh:4:3 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]

✗ 1 issue: unbounded-loop 1 (1 file, 1 function)
$ rm -f sleeps; timeout 1 bash deploy.sh "$DOWN"; echo "exit status: $?"
exit status: 124
$ (( $(wc -l <sleeps) > 30 )) && echo "more than 30 tries"
more than 30 tries
```

## How to fix it

Put the bound in the condition, where a reader sees it: a number of tries
or a deadline, then a clear error.

### Compliant solution

```bash file=deploy.sh
#!/usr/bin/env bash
wait_up() {
  local url="$1" tries=0
  until curl -fs -o /dev/null "$url"; do
    tries=$((tries + 1))
    ((tries < 30)) || { echo "gave up on $url" >&2; return 1; }
    sleep 2
  done
  echo "up: $url"
}
wait_up "$1"
```

The service is down: the script gives up after 30 tries, with a pause
between each, and fails. When it is up, it goes on at once.

```console requires=python3,curl
$ bashq check --rule unbounded-loop deploy.sh
✓ No issues (1 file, 1 function)
$ rm -f sleeps; bash deploy.sh "$DOWN"; echo "exit status: $?"
gave up on http://127.0.0.1:…/
exit status: 1
$ wc -l <sleeps
29
$ bash deploy.sh "$UP"; echo "exit status: $?"
up: http://127.0.0.1:…/
exit status: 0
```

## What bashq reports

A `while` or `until` loop whose condition is one command among `true`, `:`,
`false` and `(( n ))` with a number, negated with `!` or not, that keeps
the loop running: `while true`, `while :`, `while (( 1 ))`, `until false`,
`while ! false`, `until ! true`.

```bash file=loops.sh
#!/usr/bin/env bash
while true; do break; done
while :; do break; done
while (( 1 )); do break; done
until false; do break; done
while ! false; do break; done
until ! true; do break; done
```

```console
$ bashq check --rule unbounded-loop loops.sh
loops.sh:2:1 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
loops.sh:3:1 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
loops.sh:4:1 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
loops.sh:5:1 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
loops.sh:6:1 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
loops.sh:7:1 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]

✗ 6 issues: unbounded-loop 6 (1 file, 0 functions)
```

None of them ends through its condition: checked 1000 times, it still
holds, and only the `break` gets out. A `return` or an `exit` gets out too.

```console
$ for cond in 'while true' 'while :' 'while (( 1 ))' 'until false' 'while ! false' 'until ! true'; do
>   bash -c "n=0; $cond; do n=\$((n + 1)); ((n < 1000)) || break; done; echo \"$cond: \$n\""
> done
while true: 1000
while :: 1000
while (( 1 )): 1000
until false: 1000
while ! false: 1000
until ! true: 1000
$ bash -c 'f() { while :; do return 3; done; }; f; echo "after return $?"'
after return 3
$ bash -c 'until false; do exit 4; done; echo never'; echo "exit status: $?"
exit status: 4
```

Every such loop is reported, even one with a counter and a `break` inside:
the bound belongs in the condition. A daemon's main loop, unbounded on
purpose, goes in the [baseline](../../docs/baseline.md) or the rule's `exclude`.

## What is not reported

- a condition that can change, such as `while read -r line` or
  `while [[ $i -lt 3 ]]`: it is a bound, and ends the loop by itself;
- a list as condition, such as `until false && true`;
- the same words in a string, a heredoc or a comment: loops are read on the
  syntax tree.

```bash file=bounds.sh
#!/usr/bin/env bash
printf 'a\nb\n' >list
n=0
while read -r line; do n=$((n + 1)); done <list
echo "lines: $n"
i=0
while [[ $i -lt 3 ]]; do i=$((i + 1)); done
echo "i: $i"
until false && true; do break; done
echo "while true; do :; done"
cat <<'EOF'
while true; do :; done
EOF
# while true; do :; done
```

```console
$ bashq check --rule unbounded-loop bounds.sh
✓ No issues (1 file, 0 functions)
$ bash bounds.sh
lines: 2
i: 3
while true; do :; done
while true; do :; done
```

## Resources

- [Bash manual: Looping Constructs](https://www.gnu.org/software/bash/manual/bash.html#Looping-Constructs)
- [TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)
