package cmd

import (
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io/ioutil"
	"math/big"
	"time"
	"yubica/pkg/yks"

	"github.com/spf13/cobra"
)

var signX509Cmd = &cobra.Command{
	Use:   "sign-x509",
	Short: "Signs a PKCS#10 CSR using a hardware-backed Root CA.",
	RunE: func(cmd *cobra.Command, args []string) error {
		lib, _ := cmd.Flags().GetString("lib")
		pin, _ := cmd.Flags().GetString("pin")
		slotStr, _ := cmd.Flags().GetString("slot")
		csrPath, _ := cmd.Flags().GetString("csr")
		profile, _ := cmd.Flags().GetString("profile")
		ttl, _ := cmd.Flags().GetString("ttl")
		out, _ := cmd.Flags().GetString("out")

		slot, err := parseInt(slotStr)
		if err != nil {
			return err
		}

		// Read the CSR.
		csrBytes, err := ioutil.ReadFile(csrPath)
		if err != nil {
			return fmt.Errorf("failed to read CSR: %w", err)
		}
		csrBlock, _ := pem.Decode(csrBytes)
		if csrBlock == nil {
			return fmt.Errorf("failed to decode CSR")
		}
		csr, err := x509.ParseCertificateRequest(csrBlock.Bytes)
		if err != nil {
			return fmt.Errorf("failed to parse CSR: %w", err)
		}
		if err := csr.CheckSignature(); err != nil {
			return fmt.Errorf("CSR signature validation failed: %w", err)
		}

		// Create the certificate template.
		serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		if err != nil {
			return fmt.Errorf("failed to generate serial number: %w", err)
		}
		template := x509.Certificate{
			SerialNumber:          serialNumber,
			Subject:               csr.Subject,
			PublicKey:             csr.PublicKey,
			NotBefore:             time.Now(),
			NotAfter:              time.Now().Add(parseTTL(ttl)),
			KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
			BasicConstraintsValid: true,
		}
		if profile == "intermediate" {
			template.IsCA = true
			template.KeyUsage |= x509.KeyUsageCertSign | x509.KeyUsageCRLSign
		}

		// Sign the certificate.
		yubiSigner, err := yks.NewYubiSigner(lib, pin, slot)
		if err != nil {
			return fmt.Errorf("failed to create yubi signer: %w", err)
		}
		defer yubiSigner.Close()

		issuerCert, err := yubiSigner.ExtractCertificate()
		if err != nil {
			return fmt.Errorf("failed to extract issuer certificate: %w", err)
		}
		template.Issuer = issuerCert.Subject

		cryptoSigner := &yks.YubiCryptoSigner{YubiSigner: yubiSigner}
		certBytes, err := x509.CreateCertificate(rand.Reader, &template, issuerCert, csr.PublicKey, cryptoSigner)
		if err != nil {
			return fmt.Errorf("failed to create certificate: %w", err)
		}

		// Write the certificate.
		certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certBytes})
		if out != "" {
			if err := ioutil.WriteFile(out, certPEM, 0644); err != nil {
				return fmt.Errorf("failed to write certificate: %w", err)
			}
		} else {
			fmt.Print(string(certPEM))
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(signX509Cmd)
	signX509Cmd.Flags().String("csr", "", "Path to PEM-encoded CSR file.")
	signX509Cmd.Flags().String("profile", "leaf", "Signing profile (intermediate, leaf).")
	signX509Cmd.Flags().String("ttl", "1y", "Validity period (e.g., 10y, 5y).")
	signX509Cmd.Flags().String("out", "", "Optional output file for signed certificate.")
	signX509Cmd.MarkFlagRequired("csr")
}
