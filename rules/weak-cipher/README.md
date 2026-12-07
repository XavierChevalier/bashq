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

```bash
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
itself warns about it, once per command
(`*** WARNING : deprecated key derivation used.`), and the key it derives
is a single sha256 of the password and the salt (md5 before OpenSSL
1.1.0), which anyone can compute: with the password `hunter2` and the salt
`0102030405060708`, the key `openssl enc -P` prints is the sha256 of the
bytes of `hunter2` followed by the eight bytes of the salt.

```text
backup.sh:12:13 error des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
backup.sh:15:1 error openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000 [weak-cipher]
```

## How to fix it

Use AES with a slow key derivation:
`openssl enc -aes-256-cbc -pbkdf2 -iter 600000 …`, or a tool made for
files: `age`, `gpg --symmetric`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Encrypts the nightly dump.
set -euo pipefail

dump="$1"
pass_file="$2"

openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -salt -pass "file:${pass_file}" -in "${dump}" -out "${dump}.enc"
```

openssl no longer warns, the dump decrypts with the same options, and the
key is no longer the sha256 of the password and the salt.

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

```bash
openssl enc -des -pbkdf2 -in a -out b
openssl enc -des-ede3-cbc -pbkdf2 -in a -out b
openssl rc4 -in a -out b
openssl enc -bf -pbkdf2 -in a -out b
openssl enc -aes-128-ecb -pbkdf2 -in a -out b
openssl genrsa -des3 -out key.pem 4096
```

ECB encrypts two equal blocks of 16 bytes the same way: 32 zeros
encrypted with `-aes-128-ecb -nopad` give the same 16 bytes twice; with
`-aes-128-cbc`, two different blocks. Decrypting DES, triple DES, RC4 or
Blowfish without the key takes far more than a short demonstration has.

## What is not reported

- `-aes-256-cbc -pbkdf2`;
- `openssl enc` with a raw key (`-K`), used as it is, with no derivation
  from a password;
- `openssl enc -base64` alone, which only encodes.

```bash
openssl enc -aes-256-cbc -pbkdf2 -in a -out b
openssl enc -aes-256-cbc -K "${key}" -iv "${iv}" -in a -out b
openssl enc -base64 -in a -out b
```

A raw key encrypts without a warning, and `openssl enc -base64` prints the
same text as `base64`, which decodes it back.

## Resources

- [OpenSSL: openssl-enc](https://docs.openssl.org/master/man1/openssl-enc/):
  `-pbkdf2`, `-iter`, and the warning about the old key derivation.
- [OWASP: Cryptographic Storage cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
