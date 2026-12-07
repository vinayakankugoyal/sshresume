package pqcrypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"testing"

	gossh "golang.org/x/crypto/ssh"
)

// startServer runs a one-shot SSH handshake on a local listener using Config.
func startServer(t *testing.T) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := gossh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config()
	cfg.NoClientAuth = true
	cfg.AddHostKey(signer)
	mldsaSigner, err := LoadOrCreateMLDSAHostKey(t.TempDir() + "/id_mldsa65")
	if err != nil {
		t.Fatal(err)
	}
	cfg.AddHostKey(mldsaSigner)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				sc, chans, reqs, err := gossh.NewServerConn(c, cfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go gossh.DiscardRequests(reqs)
				for ch := range chans {
					ch.Reject(gossh.Prohibited, "test")
				}
			}()
		}
	}()
	return ln.Addr().String()
}

func dial(addr string, kex, ciphers []string) (*gossh.Client, error) {
	return gossh.Dial("tcp", addr, &gossh.ClientConfig{
		User:            "test",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Config: gossh.Config{
			KeyExchanges: kex,
			Ciphers:      ciphers,
		},
	})
}

func TestPostQuantumKexAccepted(t *testing.T) {
	addr := startServer(t)
	c, err := dial(addr, []string{gossh.KeyExchangeMLKEM768X25519}, nil)
	if err != nil {
		t.Fatalf("mlkem768x25519 handshake failed: %v", err)
	}
	c.Close()
}

func TestClassicalKexRejected(t *testing.T) {
	addr := startServer(t)
	classical := []string{
		gossh.KeyExchangeCurve25519,
		gossh.KeyExchangeECDHP256,
		gossh.KeyExchangeECDHP384,
		gossh.KeyExchangeECDHP521,
		gossh.KeyExchangeDH14SHA256,
		gossh.KeyExchangeDH16SHA512,
	}
	for _, kex := range classical {
		if c, err := dial(addr, []string{kex}, nil); err == nil {
			c.Close()
			t.Errorf("classical kex %s was accepted", kex)
		}
	}
}

func TestWeakCiphersRejected(t *testing.T) {
	addr := startServer(t)
	kex := []string{gossh.KeyExchangeMLKEM768X25519}
	for _, cipher := range []string{gossh.CipherAES128GCM, gossh.CipherAES128CTR, gossh.CipherAES192CTR, gossh.CipherAES256CTR} {
		if c, err := dial(addr, kex, []string{cipher}); err == nil {
			c.Close()
			t.Errorf("cipher %s was accepted", cipher)
		}
	}
}
