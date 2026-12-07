[Documentation](../../docs/README.md) › [Rules](../README.md) › `insecure-random`

# insecure-random

| Reports | Default |
| --- | --- |
| $RANDOM makes a password, token or file name | on |

## Why is this an issue?

`$RANDOM` makes something that must be unguessable. It has 32768 values
and comes from a generator that a seed replays: an attacker lists them all
in well under a second, and finds the password among them.

### Noncompliant code example

```bash file=provision.sh
#!/usr/bin/env bash
# Creates the database user.
set -euo pipefail

user="app"
db_password="app-${RANDOM}"
echo "${user}:${db_password}" >credentials
```

bashq reports the password, and bash shows why: `$RANDOM` is never below 0
nor above 32767, and the list of every password the script can make,
written in a fraction of a second, holds the one it made.

```console
$ bashq check --rule insecure-random provision.sh
provision.sh:6:1 warning $RANDOM makes db_password: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32) [insecure-random]

✗ 1 issue: insecure-random 1 (1 file, 0 functions)
$ bash provision.sh
$ bash -c 'RANDOM=1 min=32768 max=-1
> for ((i = 0; i < 200000; i++)); do
>   r=$RANDOM; ((r < min)) && min=$r; ((r > max)) && max=$r
> done
> echo "min ${min}, max ${max}"'
min 0, max 32767
$ start=${EPOCHREALTIME/./}
> for ((i = 0; i < 32768; i++)); do echo "app-${i}"; done >guesses
> (( ${EPOCHREALTIME/./} - start < 1000000 )) && echo "32768 guesses in under a second"
32768 guesses in under a second
$ wc -l <guesses
32768
$ grep -cx "$(cut -d: -f2 credentials)" guesses
1
```

A seed replays the whole sequence:

```console
$ [[ "$(bash -c 'RANDOM=42; echo $RANDOM $RANDOM $RANDOM')" == "$(bash -c 'RANDOM=42; echo $RANDOM $RANDOM $RANDOM')" ]] && echo "the same three values"
the same three values
```

## How to fix it

Read the system's cryptographic generator: `openssl rand -hex 32`,
`head -c 32 /dev/urandom | base64`, or `$SRANDOM` in bash 5.1 and later.
For a temporary file, `mktemp`.

### Compliant solution

```bash file=provision.sh
#!/usr/bin/env bash
# Creates the database user.
set -euo pipefail

user="app"
db_password="$(openssl rand -hex 32)"
echo "${user}:${db_password}" >credentials
```

```console requires=openssl
$ bashq check --rule insecure-random provision.sh
✓ No issues (1 file, 0 functions)
$ bash provision.sh && cut -d: -f2 credentials | grep -cE '^[0-9a-f]{64}$'
1
$ head -c 32 /dev/urandom | base64 | grep -cE '^[A-Za-z0-9+/]{43}=$'
1
```

`$SRANDOM` goes past 32767, and a seed does not replay it:

```console
$ bash -c 'for i in 1 2 3 4 5 6 7 8; do echo "${SRANDOM}"; done' | sort -n | tail -1 | awk '{ print ($1 > 32767) ? "past 32767" : "not past" }'
past 32767
$ [[ "$(bash -c 'SRANDOM=42; echo $SRANDOM $SRANDOM')" != "$(bash -c 'SRANDOM=42; echo $SRANDOM $SRANDOM')" ]] && echo "two different sequences"
two different sequences
```

It reads the kernel's generator, `getrandom`:

```console requires=strace
$ count() { strace -f -e trace=getrandom bash -c "$1" 2>&1 >/dev/null | grep -c '^getrandom('; }
> (( $(count ': $SRANDOM') > $(count ':') )) && echo "\$SRANDOM calls getrandom"
$SRANDOM calls getrandom
```

## What bashq reports

- an assignment of a value using `$RANDOM` (or `RANDOM` in `$(( … ))`) to
  a variable named like a secret: password, passphrase, secret, token,
  key, salt, nonce, OTP, PIN, session ID, cookie;
- a path in `/tmp`, `/var/tmp` or `/dev/shm` named with `$RANDOM`
  (`/tmp/build.$RANDOM`): another user guesses it and creates it first;
- `$RANDOM` hashed into something that looks random
  (`echo $RANDOM | md5sum`): still 32768 values.

```bash file=forms.sh
api_token="$(( RANDOM * RANDOM ))"
session_id=$RANDOM
echo data >"/tmp/build.$RANDOM"
work="/var/tmp/job-${RANDOM}"
token="$(echo $RANDOM | md5sum | cut -c1-32)"
```

```console
$ bashq check --rule insecure-random forms.sh
forms.sh:1:1 warning $RANDOM makes api_token: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32) [insecure-random]
forms.sh:2:1 warning $RANDOM makes session_id: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32) [insecure-random]
forms.sh:3:12 warning $RANDOM names a temporary file another user can guess and create first: make it with mktemp [insecure-random]
forms.sh:4:6 warning $RANDOM names a temporary file another user can guess and create first: make it with mktemp [insecure-random]
forms.sh:5:1 warning $RANDOM makes token: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32) [insecure-random]
forms.sh:5:10 warning hashing $RANDOM does not make it less guessable: 32768 values; read /dev/urandom (openssl rand -hex 32) [insecure-random]

✗ 6 issues: insecure-random 6 (1 file, 0 functions)
```

A name in `/tmp` made with `$RANDOM` is one of 32768: another user creates
them all first, as links to a file of theirs, and the script writes into
it. Here the current directory stands for `/tmp` (in a sticky `/tmp`,
Linux's `fs.protected_symlinks` refuses to follow another user's link, but
the name is still taken first):

```console requires=python3
$ python3 -c 'import os; [os.symlink("stolen", "build.%d" % i) for i in range(32768)]'
$ bash -c 'echo "db dump" >"build.$RANDOM"'; echo "exit status: $?"
exit status: 0
$ cat stolen
db dump
```

`mktemp` makes a new file that only its owner reads, under a name with 10
random characters:

```console
$ file="$(mktemp "${PWD}/tmp.XXXXXXXXXX")"; stat -c %A "${file}"; basename "${file}" | grep -cE '^tmp\.[A-Za-z0-9]{10}$'
-rw-------
1
```

A hash of `$RANDOM` is one of the 32768 hashes of its values:

```console requires=python3
$ token="$(bash -c 'echo $RANDOM | md5sum | cut -c1-32')"
> python3 -c '
> import hashlib, sys
> print(sum(hashlib.md5(b"%d\n" % i).hexdigest() == sys.argv[1] for i in range(32768)))' "${token}"
1
```

## What is not reported

- `$RANDOM` for jitter or a port (`sleep $((RANDOM % 5))`), where a guess
  harms nobody;
- `$SRANDOM` (bash 5.1), which reads the system's cryptographic generator,
  as shown above.

```bash file=silent.sh
sleep $((RANDOM % 5))
port=$((20000 + RANDOM % 1000))
token="$SRANDOM$SRANDOM"
```

```console
$ bashq check --rule insecure-random silent.sh
✓ No issues (1 file, 0 functions)
```

bash seeds `$RANDOM` from its process ID and the time; that is not shown
here: choosing both needs tools a page does not install.

## Resources

- [Bash manual: Bash Variables](https://www.gnu.org/software/bash/manual/bash.html#Bash-Variables):
  `RANDOM` and `SRANDOM`.
- [OWASP: Cryptographic Storage cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
