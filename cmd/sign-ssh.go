package cmd

import (
	"fmt"
	"io/ioutil"
	"strings"
	"time"
	"yubica/pkg/yks"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

var signSshCmd = &cobra.Command{
	Use:   "sign-ssh",
	Short: "Signs a user’s SSH public key using the hardware CA.",
	RunE: func(cmd *cobra.Command, args []string) error {
		lib, _ := cmd.Flags().GetString("lib")
		pin, _ := cmd.Flags().GetString("pin")
		slotStr, _ := cmd.Flags().GetString("slot")
		in, _ := cmd.Flags().GetString("in")
		principals, _ := cmd.Flags().GetString("principals")
		id, _ := cmd.Flags().GetString("id")
		ttl, _ := cmd.Flags().GetString("ttl")
		out, _ := cmd.Flags().GetString("out")

		slot, err := parseInt(slotStr)
		if err != nil {
			return err
		}

		// Read the public key.
		pubKeyBytes, err := ioutil.ReadFile(in)
		if err != nil {
			return fmt.Errorf("failed to read public key: %w", err)
		}
		pubKey, _, _, _, err := ssh.ParseAuthorizedKey(pubKeyBytes)
		if err != nil {
			return fmt.Errorf("failed to parse public key: %w", err)
		}

		// Create the certificate.
		cert := &ssh.Certificate{
			Key:         pubKey,
			CertType:    ssh.UserCert,
			KeyId:       id,
			ValidBefore: uint64(time.Now().Add(parseTTL(ttl)).Unix()),
			ValidAfter:  uint64(time.Now().Unix()),
			Permissions: ssh.Permissions{
				CriticalOptions: map[string]string{},
				Extensions:      map[string]string{},
			},
		}
		if principals != "" {
			cert.ValidPrincipals = strings.Split(principals, ",")
		}

		// Sign the certificate.
		yubiSigner, err := yks.NewYubiSigner(lib, pin, slot)
		if err != nil {
			return fmt.Errorf("failed to create yubi signer: %w", err)
		}
		defer yubiSigner.Close()

		sshSigner := &yks.YubiSSHSigner{YubiSigner: yubiSigner}
		if err := cert.SignCert(nil, sshSigner); err != nil {
			return fmt.Errorf("failed to sign certificate: %w", err)
		}

		// Write the certificate.
		certBytes := ssh.MarshalAuthorizedKey(cert)
		if out != "" {
			if err := ioutil.WriteFile(out, certBytes, 0644); err != nil {
				return fmt.Errorf("failed to write certificate: %w", err)
			}
		} else {
			fmt.Print(string(certBytes))
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(signSshCmd)
	signSshCmd.Flags().String("in", "", "Path to user’s public key file.")
	signSshCmd.Flags().String("principals", "", "Comma-separated list of logins.")
	signSshCmd.Flags().String("id", "", "Optional Key ID string. Defaults to SHA256 fingerprint.")
	signSshCmd.Flags().String("ttl", "52w", "Optional validity period (default: 52w).")
	signSshCmd.Flags().String("out", "", "Optional output path for the certificate.")
	signSshCmd.MarkFlagRequired("in")
	signSshCmd.MarkFlagRequired("principals")
}
