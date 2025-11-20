package cmd

import (
	"fmt"
	"os"
	"yubica/pkg/yks"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

var extractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extracts the X.509 certificate and converts it to OpenSSH format.",
	RunE: func(cmd *cobra.Command, args []string) error {
		lib, _ := cmd.Flags().GetString("lib")
		pin, _ := cmd.Flags().GetString("pin")
		slotStr, _ := cmd.Flags().GetString("slot")
		out, _ := cmd.Flags().GetString("out")

		slot, err := parseInt(slotStr)
		if err != nil {
			return err
		}

		yubiSigner, err := yks.NewYubiSigner(lib, pin, slot)
		if err != nil {
			return fmt.Errorf("failed to create yubi signer: %w", err)
		}
		defer yubiSigner.Close()

		cert, err := yubiSigner.ExtractCertificate()
		if err != nil {
			return fmt.Errorf("failed to extract certificate: %w", err)
		}

		sshPubKey, err := ssh.NewPublicKey(cert.PublicKey)
		if err != nil {
			return fmt.Errorf("failed to create ssh public key: %w", err)
		}

		authorizedKey := ssh.MarshalAuthorizedKey(sshPubKey)

		if out != "" {
			if err := os.WriteFile(out, authorizedKey, 0644); err != nil {
				return fmt.Errorf("failed to write to file: %w", err)
			}
		} else {
			fmt.Print(string(authorizedKey))
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(extractCmd)
	extractCmd.Flags().String("out", "", "Optional output file path. Defaults to stdout.")
}
