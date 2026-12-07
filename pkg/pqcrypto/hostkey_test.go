package pqcrypto

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"testing"

	gossh "golang.org/x/crypto/ssh"
)

func TestMLDSAHostKeyPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".ssh", "id_mldsa65")

	first, err := LoadOrCreateMLDSAHostKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := first.PublicKey().Type(); got != gossh.KeyAlgoMLDSA65 {
		t.Fatalf("key type = %s, want %s", got, gossh.KeyAlgoMLDSA65)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("seed file mode = %v, err = %v; want 0600", info.Mode().Perm(), err)
	}

	second, err := LoadOrCreateMLDSAHostKey(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.PublicKey().Marshal(), second.PublicKey().Marshal()) {
		t.Fatal("reloading the key produced a different public key")
	}

	pubFile, err := os.ReadFile(path + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	pub, _, _, _, err := gossh.ParseAuthorizedKey(pubFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pub.Marshal(), first.PublicKey().Marshal()) {
		t.Fatal(".pub file does not match the private key")
	}
}

func TestMLDSAHostKeyRejectsGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "id_mldsa65")
	if err := os.WriteFile(path, []byte("not a key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateMLDSAHostKey(path); err == nil {
		t.Fatal("expected an error for a corrupt key file")
	}
}

// TestHostKeyNegotiation checks that a server with both keys hands out
// ML-DSA to clients asking for it and Ed25519 to clients that can't.
func TestHostKeyNegotiation(t *testing.T) {
	addr := startServer(t)
	for _, algo := range []string{gossh.KeyAlgoMLDSA65, gossh.KeyAlgoED25519} {
		var got string
		c, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{
			User:              "test",
			HostKeyAlgorithms: []string{algo},
			HostKeyCallback: func(_ string, _ net.Addr, key gossh.PublicKey) error {
				got = key.Type()
				return nil
			},
		})
		if err != nil {
			t.Fatalf("%s: handshake failed: %v", algo, err)
		}
		c.Close()
		if got != algo {
			t.Errorf("asked for %s host key, got %s", algo, got)
		}
	}
}
