package cmd

import (
	"backend/config"
	"backend/internal"
	"backend/logger"
	"fmt"
	"io"
	"time"

	"github.com/free-ran-ue/util"
	"github.com/spf13/cobra"
)

var backupCmd = &cobra.Command{
	Use:   "backup <out.zip | dir>",
	Short: "Write a backup zip of all data (stop the server first)",
	Long: "Write the same backup zip as the download on the 備份與還原 page, from the database of\n" +
		"the config. Into a directory, the file gets the download's name (artemis-backup-<time>.zip).\n" +
		"The file is created with mode 0600 (it holds every password hash). The server must be\n" +
		"stopped: the database can be open in one process only.",
	Args:         cobra.ExactArgs(1),
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runBackup(configPath(cmd), args[0], cmd.OutOrStdout())
	},
}

var restoreCmd = &cobra.Command{
	Use:   "restore <backup.zip>",
	Short: "Replace all data with a backup zip (stop the server first)",
	Long: "Restore a backup zip into the database of the config, exactly like the restore on the\n" +
		"備份與還原 page (same validation, all or nothing), but without its upload limit\n" +
		"(backend.backup.maxUploadSize). The server must be stopped: the database can be open in\n" +
		"one process only. The maintenance lock is left as it is.",
	Args:         cobra.ExactArgs(1),
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runRestore(configPath(cmd), args[0], cmd.OutOrStdout())
	},
}

func configPath(cmd *cobra.Command) string {
	path, err := cmd.Flags().GetString("config")
	if err != nil {
		panic(err)
	}
	return path
}

// loadOfflineConfig reads the config for a command that opens the database
// without the server. The JWT secret is not needed, so not checked.
func loadOfflineConfig(path string) (*config.Config, *logger.BackendLogger, error) {
	cfg := config.Config{}
	if err := util.LoadFromYaml(path, &cfg); err != nil {
		return nil, nil, fmt.Errorf("cannot read %s: %v", path, err)
	}
	// warnings and errors only: the result is printed on stdout
	return &cfg, logger.NewBackendLogger("warn", "", true), nil
}

func runBackup(cfgPath, out string, stdout io.Writer) error {
	cfg, lg, err := loadOfflineConfig(cfgPath)
	if err != nil {
		return err
	}
	path, counts, err := internal.BackupToFile(cfg, lg, out)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Backup written to %s\n%s\n", path, internal.FormatBackupCounts(counts))
	return nil
}

func runRestore(cfgPath, path string, stdout io.Writer) error {
	cfg, lg, err := loadOfflineConfig(cfgPath)
	if err != nil {
		return err
	}
	resp, err := internal.RestoreFromFile(cfg, lg, path)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "Backup restored (taken %s)\n%s\n", resp.CreatedAt.Format(time.RFC3339), internal.FormatBackupCounts(&resp.Counts))
	return nil
}
