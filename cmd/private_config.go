package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/roth-andreas/gosungrow-home-assistant/iSolarCloud/api/GoStruct/output"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func preparePrivateConfiguration(command *cobra.Command) error {
	path := cmds.Unify.GetConfigFile()
	flag := command.Flags().Lookup("config")
	if flag != nil && flag.Changed {
		path = flag.Value.String()
	} else if env, ok := os.LookupEnv("GOSUNGROW_CONFIG"); ok {
		path = env
	}
	if err := output.EnsurePrivateParents(filepath.Dir(path)); err != nil {
		return err
	}
	if info, err := os.Stat(path); err == nil && !info.Mode().IsRegular() {
		return errors.New("configuration path is not a regular file")
	}
	if err := os.Chmod(path, 0600); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := output.FileWrite(path, map[string]interface{}{}, 0600); err != nil {
			return err
		}
	}
	cmds.Unify.GetViper().SetConfigPermissions(0600)
	return nil
}

func writePrivateConfiguration() error {
	settings := cmds.Unify.GetViper().AllSettings()
	cmds.Unify.GetCmd().PersistentFlags().VisitAll(func(flag *pflag.Flag) {
		if flag.Value.Type() == "duration" {
			settings[flag.Name] = flag.Value.String()
		} else {
			settings[flag.Name] = flag.Value
		}
	})
	return output.FileWrite(cmds.Unify.GetConfigFile(), settings, 0600)
}

func installPrivateConfigCommands(root *cobra.Command) {
	for _, group := range root.Commands() {
		if group.Name() != "config" {
			continue
		}
		group.RunE = func(command *cobra.Command, args []string) error { return command.Help() }
		for _, command := range group.Commands() {
			if command.Name() == "read" {
				command.RunE = func(command *cobra.Command, args []string) error {
					return json.NewEncoder(command.OutOrStdout()).Encode(configurationSummary(root))
				}
			}
			if command.Name() == "write" {
				command.RunE = func(command *cobra.Command, args []string) error {
					if len(args) > 0 {
						cmds.Unify.Commands.CmdConfig.SetPath(args[0])
					}
					return writePrivateConfiguration()
				}
			}
		}
	}
}

func configurationSummary(root *cobra.Command) map[string]string {
	summary := make(map[string]string)
	root.PersistentFlags().VisitAll(func(flag *pflag.Flag) {
		value := flag.Value.String()
		key := strings.ToLower(flag.Name)
		if value != "" && (strings.Contains(key, "password") || strings.Contains(key, "token") || key == "user" || key == "mqtt-user" || strings.Contains(key, "private-key")) {
			value = "<redacted>"
		}
		summary[flag.Name] = value
	})
	return summary
}
