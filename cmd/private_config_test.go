package cmd

import (
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/MickMake/GoUnify/Unify"
	"github.com/spf13/cobra"
)

func TestPrivateConfigWriteAndMQTTTLSPrecedence(t *testing.T) {
	old := cmds
	t.Cleanup(func() { cmds = old })
	framework := Unify.New(Unify.Options{BinaryName: "GoSungrow", BinaryVersion: "test", EnvPrefix: "GOSUNGROW"}, Unify.Flags{})
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"mqtt-tls":true,"mqtt-ca-file":"stale.pem"}`), 0644); err != nil {
		t.Fatal(err)
	}
	framework.Commands.CmdConfig.SetPath(path)
	mqtt := NewCmdMqtt("")
	mqtt.AttachFlags(framework.GetCmd(), framework.GetViper())
	framework.GetCmd().PersistentFlags().String("password", "", "password")
	cmds.Unify, cmds.Mqtt = framework, mqtt
	t.Setenv("GOSUNGROW_PASSWORD", "sentinel-password")
	t.Setenv("GOSUNGROW_MQTT_TLS", "true")
	framework.GetCmd().SetArgs([]string{"config", "write", "--config=" + path, "--mqtt-tls=false", "--mqtt-ca-file="})
	if err := framework.Execute(); err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings map[string]any
	if err := json.Unmarshal(bytes, &settings); err != nil {
		t.Fatal(err)
	}
	if settings["mqtt-tls"] != false || settings["mqtt-ca-file"] != "" || settings["password"] != "sentinel-password" {
		t.Fatal("configuration did not preserve explicit settings and environment credentials")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatalf("config mode=%o", info.Mode().Perm())
	}
}

func TestPrivateConfigCommandsRedactSecrets(t *testing.T) {
	if flag.Arg(0) == "config" {
		cmds.Unify.GetCmd().SetArgs(flag.Args())
		if err := Execute(); err != nil {
			t.Fatal(err)
		}
		return
	}

	t.Setenv("GOSUNGROW_PASSWORD", "sentinel-api-password")
	t.Setenv("GOSUNGROW_MQTT_PASSWORD", "sentinel-mqtt-password")
	for _, command := range []string{"read", "write"} {
		t.Run(command, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(`{"password":"sentinel-api-password","mqtt-password":"sentinel-mqtt-password"}`), 0644); err != nil {
				t.Fatal(err)
			}
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			process := exec.Command(os.Args[0], "-test.run=^TestPrivateConfigCommandsRedactSecrets$", "--", "config", command, "--config="+path)
			captured, err := process.CombinedOutput()
			if err != nil {
				t.Fatalf("config %s failed: %v", command, err)
			}
			if strings.Contains(string(captured), "sentinel-api-password") || strings.Contains(string(captured), "sentinel-mqtt-password") {
				t.Fatal("configuration command printed a password")
			}
			if command == "read" && !strings.Contains(string(captured), "redacted") {
				t.Fatal("configuration read did not report redacted settings")
			}
			after, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS != "windows" && command == "write" && os.SameFile(before, after) {
				t.Fatal("configuration write did not atomically replace the destination")
			}
		})
	}
}

func TestConfigurationSummaryRedactsSecrets(t *testing.T) {
	root := &cobra.Command{Use: "test"}
	root.PersistentFlags().String("password", "sentinel", "password")
	root.PersistentFlags().String("mqtt-password", "sentinel", "password")
	root.PersistentFlags().String("user", "sentinel", "user")
	root.PersistentFlags().String("supervisor-token", "sentinel", "token")
	root.PersistentFlags().String("empty-token", "", "token")
	summary := configurationSummary(root)
	for _, key := range []string{"password", "mqtt-password", "user", "supervisor-token"} {
		if summary[key] != "<redacted>" {
			t.Fatal("secret in configuration output")
		}
	}
	if summary["empty-token"] != "" {
		t.Fatal("empty token changed")
	}
}
