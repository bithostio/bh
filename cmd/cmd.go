package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/bithostio/bh/internal/api"
	"github.com/bithostio/bh/internal/cli"
	"github.com/bithostio/bh/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "bh",
	Short: "Bithost.io CLI - create and manage cloud servers",
	Long: `Bithost.io CLI - create and manage cloud servers.

Run 'bh manage' for interactive mode, or 'bh auth' to get started.`,
	SilenceErrors: true,
	SilenceUsage:  true,
}

// newClient builds an API client that waits out Bithost's rate limits and
// sends throttled requests again, so scripts finish instead of failing
func newClient(cfg *config.Config) *api.Client {
	client := api.NewClient(cfg.BaseURL, cfg.APIKey)
	client.RateLimited = func(wait time.Duration) bool {
		message := fmt.Sprintf("Rate limited by Bithost. Retrying in %s...", api.FormatWait(wait))
		fmt.Fprintf(os.Stderr, "\r\033[K%s\n", cli.Yellow(message))
		return true
	}
	return client
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, cli.Red(err.Error()))
		os.Exit(1)
	}
}
