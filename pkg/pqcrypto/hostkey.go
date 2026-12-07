package pqcrypto

import (
	"crypto/mldsa"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/charmbracelet/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// mldsaPEMType labels the PEM block that holds the 32-byte ML-DSA-65 seed.
// No OpenSSH private key format exists for ML-DSA yet, so the seed is stored
// on its own. The full private key is derived from it at startup.
const mldsaPEMType = "ML-DSA-65 PRIVATE KEY SEED"

// LoadOrCreateMLDSAHostKey reads the ML-DSA-65 host key seed at path, creating
// a new key (and a matching path+".pub" in authorized_keys format) if the file
// does not exist.
func LoadOrCreateMLDSAHostKey(path string) (gossh.Signer, error) {
	key, err := loadMLDSAKey(path)
	if errors.Is(err, fs.ErrNotExist) {
		key, err = createMLDSAKey(path)
	}
	if err != nil {
		return nil, err
	}
	return gossh.NewSignerFromKey(key)
}

func loadMLDSAKey(path string) (*mldsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != mldsaPEMType {
		return nil, fmt.Errorf("%s: expected a %q PEM block", path, mldsaPEMType)
	}
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return key, nil
}

func createMLDSAKey(path string) (*mldsa.PrivateKey, error) {
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	seed := pem.EncodeToMemory(&pem.Block{Type: mldsaPEMType, Bytes: key.Bytes()})
	if err := os.WriteFile(path, seed, 0o600); err != nil {
		return nil, err
	}
	pub, err := gossh.NewPublicKey(key.PublicKey())
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path+".pub", gossh.MarshalAuthorizedKey(pub), 0o644); err != nil {
		return nil, err
	}
	return key, nil
}

// WithMLDSAHostKey is a wish/ssh server option that adds an ML-DSA-65 host key
// alongside any other host keys, loading it from path or creating it there.
//
// The client picks which host key to verify. Clients that support ML-DSA can
// use this one; stock OpenSSH (as of 10.3) can't, and falls back to Ed25519.
func WithMLDSAHostKey(path string) ssh.Option {
	return func(s *ssh.Server) error {
		signer, err := LoadOrCreateMLDSAHostKey(path)
		if err != nil {
			return fmt.Errorf("ML-DSA host key: %w", err)
		}
		s.AddHostKey(signer)
		return nil
	}
}
