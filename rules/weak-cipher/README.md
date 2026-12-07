[Documentation](../../docs/README.md) › [Rules](../README.md) › `weak-cipher`

# weak-cipher

| Reports | Default |
| --- | --- |
| openssl encrypts with a broken cipher | on, error |

## Why is this an issue?

openssl encrypts with a broken cipher, or derives the key from a password
the fast, old way. The data can be decrypted without the key: DES, RC4 or
Blowfish fall to known attacks, and a key that is one hash of the password
lets an attacker try billions of passwords a second. The severity is
`error`.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
# Encrypts the nightly dump twice: one
# copy for the old restore script, one
# for the new one.
set -euo pipefail

dump="$1"
pass_file="$2"

# The old restore script reads
# triple DES.
openssl enc -des3 -salt -pass "file:${pass_file}" -in "${dump}" -out "${dump}.des3"

# The new one reads AES.
openssl enc -aes-256-cbc -salt -pass "file:${pass_file}" -in "${dump}" -out "${dump}.enc"
```

bashq reports triple DES, and the key derivation of both commands. openssl
itself warns about the second, and the key it derives is a single sha256 of
the password and the salt (md5 before OpenSSL 1.1.0), which anyone can
compute:

```console requires=openssl
$ bashq check --rule weak-cipher backup.sh
backup.sh:12:13 error des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
backup.sh:15:1 error openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000 [weak-cipher]

✗ 2 issues: weak-cipher 2 (1 file, 0 functions)
$ echo "INSERT INTO users VALUES ('ada');" >dump.sql; echo "hunter2" >pass
$ bash backup.sh dump.sql pass; echo "exit status: $?"
*** WARNING : deprecated key derivation used.
Using -iter or -pbkdf2 would be better.
*** WARNING : deprecated key derivation used.
Using -iter or -pbkdf2 would be better.
exit status: 0
$ openssl enc -aes-256-cbc -pass pass:hunter2 -S 0102030405060708 -P 2>/dev/null | grep '^key='
key=DFE64DD966C53CABB5E8CEA39E74D4A4F8BC3D6A82A7A3A823417D707EBE109C
$ printf 'hunter2\x01\x02\x03\x04\x05\x06\x07\x08' | sha256sum | cut -d' ' -f1 | tr a-f A-F
DFE64DD966C53CABB5E8CEA39E74D4A4F8BC3D6A82A7A3A823417D707EBE109C
```

## How to fix it

Use AES with a slow key derivation:
`openssl enc -aes-256-cbc -pbkdf2 -iter 600000 …`, or a tool made for
files: `age`, `gpg --symmetric`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Encrypts the nightly dump.
set -euo pipefail

dump="$1"
pass_file="$2"

openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -salt -pass "file:${pass_file}" -in "${dump}" -out "${dump}.enc"
```

openssl no longer warns, the dump decrypts with the same options, and the
key is no longer the sha256 of the password and the salt:

```console requires=openssl
$ bashq check --rule weak-cipher backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh dump.sql pass; echo "exit status: $?"
exit status: 0
$ openssl enc -d -aes-256-cbc -pbkdf2 -iter 600000 -pass file:pass -in dump.sql.enc
INSERT INTO users VALUES ('ada');
$ sha="$(printf 'hunter2\x01\x02\x03\x04\x05\x06\x07\x08' | sha256sum | cut -d' ' -f1 | tr a-f A-F)"
> openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -pass pass:hunter2 -S 0102030405060708 -P | grep -c "^key=${sha}$"
0
```

## What bashq reports

In `openssl` commands:

- a broken cipher: DES and triple DES (`-des`, `-des3`, `-des-ede3-cbc`…),
  RC2, RC4, Blowfish (`-bf`), CAST, SEED, IDEA, as an option or a
  subcommand (`openssl rc4`), also protecting a key (`openssl genrsa
  -des3`);
- the ECB mode (`-aes-128-ecb`), which encrypts equal blocks the same way
  and lets the shape of the data show through;
- `openssl enc` with a cipher and a password but neither `-pbkdf2` nor
  `-iter`: the key is one round of hashing of the password.

```bash file=forms.sh
openssl enc -des -pbkdf2 -in a -out b
openssl enc -des-ede3-cbc -pbkdf2 -in a -out b
openssl rc4 -in a -out b
openssl enc -bf -pbkdf2 -in a -out b
openssl enc -aes-128-ecb -pbkdf2 -in a -out b
openssl genrsa -des3 -out key.pem 4096
```

```console
$ bashq check --rule weak-cipher forms.sh
forms.sh:1:13 error des is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
forms.sh:2:13 error des-ede3-cbc is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
forms.sh:3:9 error rc4 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
forms.sh:4:13 error bf is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
forms.sh:5:13 error aes-128-ecb is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
forms.sh:6:16 error des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]

✗ 6 issues: weak-cipher 6 (1 file, 0 functions)
```

ECB encrypts two equal blocks of 16 bytes the same way; CBC does not:

```console requires=openssl
$ key=000102030405060708090a0b0c0d0e0f
$ printf '%032d' 0 | openssl enc -aes-128-ecb -K "${key}" -nopad | od -An -tx1 -v -w16
 9b b5 f6 01 88 4f cd 6f 6e 29 b2 3f 82 cc a7 7a
 9b b5 f6 01 88 4f cd 6f 6e 29 b2 3f 82 cc a7 7a
$ printf '%032d' 0 | openssl enc -aes-128-cbc -K "${key}" -iv "${key}" -nopad | od -An -tx1 -v -w16
 03 f2 c3 bd ca 82 6b f0 82 d7 cf b0 35 cd b8 c1
 cd 55 33 a0 58 8c 1e b4 90 41 5d b1 ee ba f4 b8
```

Decrypting DES, triple DES, RC4 or Blowfish without the key is not shown
here: it takes far more than the seconds a page has.

## What is not reported

- `-aes-256-cbc -pbkdf2`;
- `openssl enc` with a raw key (`-K`), used as it is, with no derivation
  from a password;
- `openssl enc -base64` alone, which only encodes.

```bash file=silent.sh
openssl enc -aes-256-cbc -pbkdf2 -in a -out b
openssl enc -aes-256-cbc -K "${key}" -iv "${iv}" -in a -out b
openssl enc -base64 -in a -out b
```

```console requires=openssl
$ bashq check --rule weak-cipher silent.sh
✓ No issues (1 file, 0 functions)
$ openssl enc -aes-128-cbc -K "${key}" -iv "${key}" -in dump.sql -out dump.raw; echo "exit status: $?"
exit status: 0
$ openssl enc -base64 -in dump.sql
SU5TRVJUIElOVE8gdXNlcnMgVkFMVUVTICgnYWRhJyk7Cg==
$ openssl enc -base64 -in dump.sql | base64 -d
INSERT INTO users VALUES ('ada');
```

## Resources

- [OpenSSL: openssl-enc](https://docs.openssl.org/master/man1/openssl-enc/):
  `-pbkdf2`, `-iter`, and the warning about the old key derivation.
- [OWASP: Cryptographic Storage cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
