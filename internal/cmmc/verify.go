package cmmc

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/blocksifrdev/OpenCMMC/internal/boundedfile"
)

// VerifySignedBundle only validates detached signature authenticity for an exact
// bundle byte sequence. Trust in the out-of-band Ed25519 public key is assumed.
// It does not prove compliance, software safety, or assessor qualification.
func VerifySignedBundle(bundlePath, signaturePath, publicKeyPath string) (string, error) {
	sigText, err := boundedfile.Read(signaturePath, 1024)
	if err != nil {
		return "", err
	}
	keyText, err := boundedfile.Read(publicKeyPath, 1024)
	if err != nil {
		return "", err
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigText)))
	if err != nil {
		return "", fmt.Errorf("signature: %w", err)
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(keyText)))
	if err != nil {
		return "", fmt.Errorf("public key: %w", err)
	}
	if len(sig) != ed25519.SignatureSize || len(key) != ed25519.PublicKeySize {
		return "", errors.New("invalid Ed25519 signature or public key size")
	}
	b, err := boundedfile.Read(bundlePath, 32<<20)
	if err != nil {
		return "", err
	}
	if !ed25519.Verify(ed25519.PublicKey(key), b, sig) {
		return "", errors.New("bundle signature verification failed")
	}
	digest := sha256.Sum256(b)
	return hex.EncodeToString(digest[:]), nil
}
