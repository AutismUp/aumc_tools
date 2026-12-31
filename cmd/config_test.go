package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AutismUp/aumc_tools/internal/config"
	"github.com/spf13/cobra"
)

// inEmptyDir runs the test in a temporary directory with no config selected
func inEmptyDir(t *testing.T) string {
	t.Helper()
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AU_CONFIG_FILE", "")
	cfgFile = ""
	t.Cleanup(func() {
		cfgFile = ""
		if err := os.Chdir(original); err != nil {
			t.Error(err)
		}
	})
	return dir
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func runCmd(cmd *cobra.Command, input string) (stdout string, err error) {
	var out bytes.Buffer
	cmd.SetArgs(nil)
	cmd.SetIn(strings.NewReader(input))
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	err = cmd.Execute()
	return out.String(), err
}

func TestFindConfigFile(t *testing.T) {
	inEmptyDir(t)
	check := func(want string) {
		t.Helper()
		if got, err := findConfigFile(); err != nil || got != want {
			t.Errorf("findConfigFile() = %q, %v; want %q", got, err, want)
		}
	}
	check("")
	write(t, "config.json", "{}")
	check("config.json")
	t.Setenv("AU_CONFIG_FILE", "/env.json")
	check("/env.json")
	cfgFile = "/flag.json"
	check("/flag.json")
}

func TestCheckConfig(t *testing.T) {
	inEmptyDir(t)
	show := func() config.Config {
		t.Helper()
		out, err := runCmd(newCheckConfigCmd(), "")
		if err != nil {
			t.Fatal(err)
		}
		var cfg config.Config
		_, body, _ := strings.Cut(out, "\n")
		if err := json.Unmarshal([]byte(body), &cfg); err != nil {
			t.Fatalf("%v in output:\n%s", err, out)
		}
		return cfg
	}

	if cfg := show(); cfg.MSMPath != config.DefaultMSMPath {
		t.Errorf("without a file: msm_path = %q", cfg.MSMPath)
	}
	write(t, "config.json", `{"msm_path": "/mine"}`)
	if cfg := show(); cfg.MSMPath != "/mine" || len(cfg.BuildConfig.TempFolders) == 0 {
		t.Errorf("with a file: %+v", cfg)
	}
}

func TestConfigErrorsAreReported(t *testing.T) {
	dir := inEmptyDir(t)
	if _, err := runCmd(newReloadConfigCmd(), ""); err == nil {
		t.Error("reload-config without a file: want error")
	}
	write(t, "config.json", `{"msm_path": `)
	for _, cmd := range []*cobra.Command{newCheckConfigCmd(), newReloadConfigCmd()} {
		if _, err := runCmd(cmd, ""); err == nil || !strings.Contains(err.Error(), "not valid") {
			t.Errorf("%s with broken JSON: err = %v", cmd.Name(), err)
		}
	}
	// A file that was asked for must exist: don't fall back to the defaults
	cfgFile = filepath.Join(dir, "typo.json")
	if _, err := loadApp(); err == nil {
		t.Error("missing --config file: want error")
	}
}

func TestReloadConfig(t *testing.T) {
	inEmptyDir(t)
	write(t, "config.json", `{}`)
	if out, err := runCmd(newReloadConfigCmd(), ""); err != nil || !strings.Contains(out, "config.json") {
		t.Errorf("out = %q, err = %v", out, err)
	}
}

func TestInit(t *testing.T) {
	inEmptyDir(t)
	if _, err := runCmd(newInitCmd(), "n\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("config.json"); !os.IsNotExist(err) {
		t.Error("answering n should create nothing")
	}
	if _, err := runCmd(newInitCmd(), ""); err == nil {
		t.Error("no answer: want error")
	}
	if _, err := runCmd(newInitCmd(), "y\n"); err != nil {
		t.Fatal(err)
	}
	write(t, "config.json", `{"msm_path": "/mine"}`)
	out, err := runCmd(newInitCmd(), "y\n")
	if err != nil || !strings.Contains(out, "not changed") {
		t.Errorf("second run: out = %q, err = %v", out, err)
	}
	if content, _ := os.ReadFile("config.json"); string(content) != `{"msm_path": "/mine"}` {
		t.Errorf("config.json was overwritten: %s", content)
	}
}
