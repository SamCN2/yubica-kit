package cmd

import (
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "yubica",
	Short: "A CLI for managing YubiKey PIV hardware.",
	Long:  `yubica is a CLI tool for managing SSH and X.509 Certificate Authorities backed by YubiKey PIV hardware.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().String("lib", "/usr/lib/x86_64-linux-gnu/libykcs11.so", "Path to PKCS#11 library")
	rootCmd.PersistentFlags().String("pin", "", "YubiKey PIN")
	rootCmd.PersistentFlags().String("slot", "82", "PIV slot to operate on")
}

func parseInt(s string) (int, error) {
	if strings.HasPrefix(s, "0x") {
		return strconv.Atoi(s[2:])
	}
	return strconv.Atoi(s)
}

func parseTTL(ttl string) time.Duration {
	d, err := time.ParseDuration(ttl)
	if err == nil {
		return d
	}

	if strings.HasSuffix(ttl, "y") {
		years, _ := strconv.Atoi(strings.TrimSuffix(ttl, "y"))
		return time.Duration(years) * 365 * 24 * time.Hour
	}

	if strings.HasSuffix(ttl, "w") {
		weeks, _ := strconv.Atoi(strings.TrimSuffix(ttl, "w"))
		return time.Duration(weeks) * 7 * 24 * time.Hour
	}

	if strings.HasSuffix(ttl, "d") {
		days, _ := strconv.Atoi(strings.TrimSuffix(ttl, "d"))
		return time.Duration(days) * 24 * time.Hour
	}

	return 52 * 7 * 24 * time.Hour // default to 52 weeks
}
