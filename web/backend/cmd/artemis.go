package cmd

import (
	"backend/config"
	"backend/internal"
	"backend/logger"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	loggergoUtil "github.com/Alonza0314/logger-go/v2/util"
	"github.com/free-ran-ue/util"
	"github.com/spf13/cobra"
)

var artemisCmd = &cobra.Command{
	Use:   "artemis",
	Short: "Artemis: a web app for writing novels",
	Long: "Artemis: a web app for writing novels.\n\n" +
		"`artemis -c config.yaml` starts the server; the backup and restore commands work on the\n" +
		"database of the same config while the server is stopped.",
	Run: artemisFunc,
	// errors of the subcommands are printed by Execute
	SilenceErrors: true,
}

func init() {
	// persistent: `artemis -c config.yaml backup ...` passes it to the
	// subcommands too
	artemisCmd.PersistentFlags().StringP("config", "c", "config.yaml", "Path to the configuration file")
	if err := artemisCmd.MarkPersistentFlagRequired("config"); err != nil {
		panic(err)
	}
	artemisCmd.AddCommand(backupCmd, restoreCmd)
}

func artemisFunc(cmd *cobra.Command, args []string) {
	configFilePath, err := cmd.Flags().GetString("config")
	if err != nil {
		panic(err)
	}

	artemisConfig := config.Config{}
	if err := util.LoadFromYaml(configFilePath, &artemisConfig); err != nil {
		panic(err)
	}

	logger := logger.NewBackendLogger(loggergoUtil.LogLevelString(artemisConfig.Logger.Level), "", true)

	// ARTEMIS_JWT_SECRET wins over backend.jwt.secret; refuse to start with
	// a secret anyone could know (a shipped default) or guess (too short)
	source := "backend.jwt.secret in " + configFilePath
	if artemisConfig.ApplyEnv() {
		source = "the " + config.JWTSecretEnv + " environment variable"
	}
	if err := config.ValidateJWTSecret(artemisConfig.Backend.JWT.Secret); err != nil {
		logger.CfgLog.Errorf("Refusing to start: %v (secret from %s)", err, source)
		os.Exit(1)
	}
	logger.CfgLog.Infof("JWT secret from %s", source)

	artemis := internal.NewBackend(&artemisConfig, logger)
	if artemis == nil {
		panic("failed to initialize the backend")
	}

	artemis.Start()
	defer artemis.Stop()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
}

func Execute() {
	if err := artemisCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "artemis: %v\n", err)
		os.Exit(1)
	}
}
