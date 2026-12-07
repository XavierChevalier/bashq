[Documentation](../README.md) › [Rules](README.md) › `weak-cipher`

# weak-cipher

| Reports | Default |
| --- | --- |
| openssl encrypts with a broken cipher | on, error |

openssl encrypts with a broken cipher, or derives the key from a password
the fast, old way. The data can be decrypted without the key. The severity
is `error`.

```text
backup.sh:12:13 error des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg [weak-cipher]
backup.sh:15:1 error openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000 [weak-cipher]
```

Reported in `openssl` commands:

- a broken cipher: DES and triple DES (`-des`, `-des3`, `-des-ede3-cbc`…),
  RC2, RC4, Blowfish (`-bf`), CAST, SEED, IDEA, as an option or a
  subcommand (`openssl rc4`), also protecting a key (`openssl genrsa
  -des3`);
- the ECB mode (`-aes-128-ecb`), which encrypts equal blocks the same way
  and lets the shape of the data show through;
- `openssl enc` with a cipher and a password but neither `-pbkdf2` nor
  `-iter`: the key is one round of hashing of the password.

Not reported: `-aes-256-cbc -pbkdf2`, `openssl enc` with a raw key
(`-K`), `openssl enc -base64` alone, which only encodes.

**Fix it.** `openssl enc -aes-256-cbc -pbkdf2 -iter 600000 …`, or a tool
made for files: `age`, `gpg --symmetric`.
