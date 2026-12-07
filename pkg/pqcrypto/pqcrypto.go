// Package pqcrypto restricts the SSH server to post-quantum algorithms.
package pqcrypto

import (
	"github.com/charmbracelet/ssh"
	gossh "golang.org/x/crypto/ssh"
)

var (
	// KeyExchanges lists the only key exchange the server offers:
	// hybrid ML-KEM-768 + X25519 (FIPS 203). The shared secret stays safe
	// against "harvest now, decrypt later" attacks as long as either half
	// holds. Clients need OpenSSH 9.9 or newer.
	KeyExchanges = []string{gossh.KeyExchangeMLKEM768X25519}

	// Ciphers lists only 256-bit-key AEAD ciphers. Grover's algorithm halves
	// the effective strength of a symmetric key, so 128-bit-key ciphers are
	// left out.
	Ciphers = []string{
		gossh.CipherChaCha20Poly1305,
		gossh.CipherAES256GCM,
	}

	// MACs only matters for non-AEAD ciphers, which are disabled above.
	// It is set anyway so that nothing weaker can be negotiated.
	MACs = []string{
		gossh.HMACSHA512ETM,
		gossh.HMACSHA256ETM,
	}
)

// Config returns a server config that only allows the algorithms above.
func Config() *gossh.ServerConfig {
	cfg := &gossh.ServerConfig{}
	cfg.KeyExchanges = KeyExchanges
	cfg.Ciphers = Ciphers
	cfg.MACs = MACs
	return cfg
}

// WithPostQuantumOnly is a wish/ssh server option that restricts every
// connection to the post-quantum algorithm set.
func WithPostQuantumOnly() ssh.Option {
	return func(s *ssh.Server) error {
		s.ServerConfigCallback = func(ssh.Context) *gossh.ServerConfig {
			return Config()
		}
		return nil
	}
}
