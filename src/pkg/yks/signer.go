package yks

import (
	"crypto"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"fmt"
	"io"
	"math/big"

	"github.com/miekg/pkcs11"
	"golang.org/x/crypto/ssh"
)

// YubiSigner is the core struct for interacting with the YubiKey.
// It does not directly implement crypto.Signer or ssh.Signer to avoid method conflicts.
// Instead, it can be wrapped by YubiCryptoSigner or YubiSSHSigner.
type YubiSigner struct {
	p          *pkcs11.Ctx
	session    pkcs11.SessionHandle
	privateKey pkcs11.ObjectHandle
	publicKey  crypto.PublicKey
	sshKey     ssh.PublicKey
}

type ecdsaSignature struct {
	R, S *big.Int
}

// NewYubiSigner initializes a new YubiSigner.
func NewYubiSigner(libraryPath, pin string, slot int) (*YubiSigner, error) {
	p := pkcs11.New(libraryPath)
	if err := p.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize PKCS#11: %w", err)
	}

	slots, err := p.GetSlotList(true)
	if err != nil {
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("failed to get slot list: %w", err)
	}

	if slot >= len(slots) {
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("slot %d not found", slot)
	}

	session, err := p.OpenSession(slots[slot], pkcs11.CKF_SERIAL_SESSION|pkcs11.CKF_RW_SESSION)
	if err != nil {
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("failed to open session: %w", err)
	}

	if pin != "" {
		if err := p.Login(session, pkcs11.CKU_USER, pin); err != nil {
			p.CloseSession(session)
			p.Finalize()
			p.Destroy()
			return nil, fmt.Errorf("failed to login: %w", err)
		}
	}

	// Find the private key object.
	template := []*pkcs11.Attribute{
		pkcs11.NewAttribute(pkcs11.CKA_CLASS, pkcs11.CKO_PRIVATE_KEY),
	}
	if err := p.FindObjectsInit(session, template); err != nil {
		p.Logout(session)
		p.CloseSession(session)
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("failed to initialize find objects: %w", err)
	}
	handles, _, err := p.FindObjects(session, 1)
	if err != nil {
		p.FindObjectsFinal(session)
		p.Logout(session)
		p.CloseSession(session)
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("failed to find objects: %w", err)
	}
	if err := p.FindObjectsFinal(session); err != nil {
		p.Logout(session)
		p.CloseSession(session)
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("failed to finalize find objects: %w", err)
	}
	if len(handles) == 0 {
		p.Logout(session)
		p.CloseSession(session)
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("private key not found in slot %d", slot)
	}
	privateKey := handles[0]

	// Find the certificate object and parse it to get the public key.
	cert, err := findCertificate(p, session)
	if err != nil {
		p.Logout(session)
		p.CloseSession(session)
		p.Finalize()
		p.Destroy()
		return nil, err // error is already descriptive
	}

	sshKey, err := ssh.NewPublicKey(cert.PublicKey)
	if err != nil {
		p.Logout(session)
		p.CloseSession(session)
		p.Finalize()
		p.Destroy()
		return nil, fmt.Errorf("failed to create ssh public key: %w", err)
	}

	return &YubiSigner{
		p:          p,
		session:    session,
		privateKey: privateKey,
		publicKey:  cert.PublicKey,
		sshKey:     sshKey,
	}, nil
}

// findCertificate is a helper to find and parse the certificate.
func findCertificate(p *pkcs11.Ctx, session pkcs11.SessionHandle) (*x509.Certificate, error) {
	certTemplate := []*pkcs11.Attribute{
		pkcs11.NewAttribute(pkcs11.CKA_CLASS, pkcs11.CKO_CERTIFICATE),
	}
	if err := p.FindObjectsInit(session, certTemplate); err != nil {
		return nil, fmt.Errorf("failed to initialize find objects for certificate: %w", err)
	}
	certHandles, _, err := p.FindObjects(session, 1)
	if err != nil {
		p.FindObjectsFinal(session)
		return nil, fmt.Errorf("failed to find objects for certificate: %w", err)
	}
	if err := p.FindObjectsFinal(session); err != nil {
		return nil, fmt.Errorf("failed to finalize find objects for certificate: %w", err)
	}
	if len(certHandles) == 0 {
		return nil, fmt.Errorf("certificate not found in slot")
	}
	certHandle := certHandles[0]

	// Get the certificate value.
	attr, err := p.GetAttributeValue(session, certHandle, []*pkcs11.Attribute{pkcs11.NewAttribute(pkcs11.CKA_VALUE, 0)})
	if err != nil {
		return nil, fmt.Errorf("failed to get certificate value: %w", err)
	}
	certBytes := attr[0].Value
	return x509.ParseCertificate(certBytes)
}

// sign performs the raw signing operation.
func (s *YubiSigner) sign(digest []byte) ([]byte, error) {
	mechanism := []*pkcs11.Mechanism{pkcs11.NewMechanism(pkcs11.CKM_ECDSA, nil)}
	if err := s.p.SignInit(s.session, mechanism, s.privateKey); err != nil {
		return nil, fmt.Errorf("failed to initialize sign: %w", err)
	}
	return s.p.Sign(s.session, digest)
}

// Public returns the crypto public key.
func (s *YubiSigner) Public() crypto.PublicKey {
	return s.publicKey
}

// SSHPublicKey returns the ssh public key.
func (s *YubiSigner) SSHPublicKey() ssh.PublicKey {
	return s.sshKey
}

func (s *YubiSigner) Close() {
	s.p.Logout(s.session)
	s.p.CloseSession(s.session)
	s.p.Finalize()
	s.p.Destroy()
}

// ExtractCertificate from a slot.
func (s *YubiSigner) ExtractCertificate() (*x509.Certificate, error) {
	return findCertificate(s.p, s.session)
}

// YubiCryptoSigner wraps YubiSigner to implement crypto.Signer.
type YubiCryptoSigner struct {
	*YubiSigner
}

// Public returns the public key.
func (s *YubiCryptoSigner) Public() crypto.PublicKey {
	return s.YubiSigner.Public()
}

// Sign implements the crypto.Signer interface.
func (s *YubiCryptoSigner) Sign(rand io.Reader, digest []byte, opts crypto.SignerOpts) ([]byte, error) {
	sig, err := s.YubiSigner.sign(digest)
	if err != nil {
		return nil, err
	}
	r := new(big.Int).SetBytes(sig[:len(sig)/2])
	sVal := new(big.Int).SetBytes(sig[len(sig)/2:])
	return asn1.Marshal(ecdsaSignature{r, sVal})
}

// YubiSSHSigner wraps YubiSigner to implement ssh.Signer.
type YubiSSHSigner struct {
	*YubiSigner
}

// PublicKey returns the ssh public key.
func (s *YubiSSHSigner) PublicKey() ssh.PublicKey {
	return s.YubiSigner.SSHPublicKey()
}

// Sign implements the ssh.Signer interface.
func (s *YubiSSHSigner) Sign(rand io.Reader, data []byte) (*ssh.Signature, error) {
	hasher := sha256.New()
	hasher.Write(data)
	digest := hasher.Sum(nil)

	sig, err := s.YubiSigner.sign(digest)
	if err != nil {
		return nil, err
	}

	r := new(big.Int).SetBytes(sig[:len(sig)/2])
	sVal := new(big.Int).SetBytes(sig[len(sig)/2:])

	sshSig := &struct {
		R, S *big.Int
	}{R: r, S: sVal}

	return &ssh.Signature{
		Format: "ecdsa-sha2-nistp256",
		Blob:   ssh.Marshal(sshSig),
	}, nil
}
