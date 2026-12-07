package weakcipher

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestWeakCipher(t *testing.T) {
	checktest.Cases(t, "weak-cipher", "", []checktest.Case{
		{"des3", "openssl enc -des3 -pbkdf2 -in a -out a.enc\n", "1:(top level)"},
		{"subcommand form", "f() {\n  openssl rc4 -pbkdf2 -in a\n}\n", "2:f"},
		{"ecb", "openssl enc -aes-128-ecb -pbkdf2 -in a\n", "1:(top level)"},
		{"a key protected with des", "openssl genrsa -des3 -out key.pem 2048\n", "1:(top level)"},
		{"strong cipher", "openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -in a\nopenssl req -new -nodes -key k\nopenssl x509 -in c -noout -dates\n", ""},
		{"enc without pbkdf2", "openssl enc -aes-256-cbc -salt -in a -out a.enc\n", "1:(top level)"},
		{"enc -a encodes the ciphertext", "openssl enc -aes-256-cbc -a -in a\n", "1:(top level)"},
		{"enc with a raw key", "openssl enc -aes-256-cbc -K \"$key\" -iv \"$iv\" -in a\n", ""},
		{"decrypting base64 is no cipher", "openssl enc -base64 -d -in a\nopenssl base64 -d -in a\n", ""},
	})
	fs, _ := checktest.Findings(t, "weak-cipher", "openssl enc -des3 -pbkdf2 -in a\n", "")
	if f := fs[0]; f.Col != 13 || f.Severity != "error" || f.Message != "des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "weak-cipher", "openssl enc -aes-256-cbc -in a\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000" {
		t.Errorf("finding = %+v", f)
	}
}
