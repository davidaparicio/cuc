/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/davidaparicio/cuc/internal"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	Timeout  = 1
	HTTPCode = 200
)

var (
	logger *zap.Logger
	// sugar     *zap.SugaredLogger
	verbose   bool
	url       string
	musicFile string
	timeout   int
	backoff   int
	httpCode  int
	// cfgFile string
	printVersion bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cuc",
	Short: "A simple URL checker",
	Long: `A very simple CLI tool to check various HTTP status.
It checks once, and fails if the status is not the expected one.
CUC can loop until the desired HTTP status is reached.
For example:

If a concert ticket webpage is available (200), or not found (404).`,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if printVersion {
			internal.PrintVersion(cmd)
			return nil
		}
		return internal.CheckURL(cmd.Context(), config(false), logger)
	},
}

// config gathers the flags.
func config(loop bool) internal.Config {
	return internal.Config{
		URL:       url,
		MusicFile: musicFile,
		Timeout:   time.Duration(timeout) * time.Second,
		HTTPCode:  httpCode,
		Loop:      loop,
	}
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.ExecuteContext(rootCmd.Context())
	if err != nil {
		os.Exit(1)
	}
}

//nolint:gochecknoinits
func init() {
	rootCmd.PersistentFlags().StringVarP(&url, "url", "u", "https://www.example.com/", "Webpage to check")
	rootCmd.PersistentFlags().StringVarP(&musicFile,
		"musicFile", "f", "./assets/mp3/ubuntu_desktop_login.mp3", "MP3 file to play if the check is successful")
	rootCmd.PersistentFlags().IntVarP(&timeout, "timeout", "t", Timeout, "Timeout in seconds")
	rootCmd.PersistentFlags().IntVarP(&httpCode, "httpCode", "c", HTTPCode, "HTTP Status Code from 100 to 599")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "d", false, "Enables debug logging")
	rootCmd.Flags().BoolVarP(&printVersion, "version", "v", false, "Print the version")

	rootCmd.AddCommand(loopCmd)
	loopCmd.PersistentFlags().IntVarP(&backoff, "backoff", "b", Backoff, "Backoff in seconds")

	rootCmd.AddCommand(versionCmd)

	cobra.OnInitialize(initConfig)
}

func initConfig() {
	zapOptions := []zap.Option{
		// skip the first caller, which is typically the logger's own function
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zapcore.FatalLevel),
	}
	if !verbose { // level "debug" is not allowed by existing core
		zapOptions = append(zapOptions, zap.IncreaseLevel(zapcore.FatalLevel))
	}
	l, err := zap.NewProduction(zapOptions...)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error during setting the Uber Zap logging: "+err.Error())
		l = zap.NewNop()
	}
	logger = l
}
