// Command blog runs the Blog server.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"

	"github.com/jwhumphries/blog/internal/config"
	"github.com/jwhumphries/blog/version"
)

func main() {
	if err := newRootCmd(afero.NewOsFs()).ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd(fsys afero.Fs) *cobra.Command {
	var configFile string
	cmd := &cobra.Command{
		Use:           "blog",
		Short:         "Blog server",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load(fsys, configFile)
			if err != nil {
				return err
			}
			return runServer(cmd.Context(), cfg)
		},
	}
	cmd.PersistentFlags().StringVar(&configFile, "config", "", "yaml config file (default ./blog.yaml if present)")
	return cmd
}
