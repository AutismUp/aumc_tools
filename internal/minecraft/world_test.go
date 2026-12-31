package minecraft

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AutismUp/aumc_tools/internal/config"
)

// fakeMSM stands in for sudo, msm and rm. Like the real MSM, it reports
// success even when a backup fails or a deletion is declined.
type fakeMSM struct {
	root          string
	calls         []string
	failOn        string // return an error for commands containing this text
	backupFails   bool
	declineDelete bool
}

func (f *fakeMSM) run(name string, args ...string) error {
	call := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, call)
	if f.failOn != "" && strings.Contains(call, f.failOn) {
		return errors.New("exit status 1")
	}

	switch {
	case strings.HasPrefix(call, "sudo msm server create "):
		return os.MkdirAll(filepath.Join(f.root, "servers", args[3]), 0755)
	case strings.HasPrefix(call, "sudo msm server delete ") && !f.declineDelete:
		return os.RemoveAll(filepath.Join(f.root, "servers", args[3]))
	case strings.HasSuffix(call, " backup") && !f.backupFails:
		dir := filepath.Join(f.root, "archives", "backups", args[1])
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, "2026-01-02-03-04-05.zip"), []byte("new"), 0644)
	case strings.HasPrefix(call, "sudo rm -rf "):
		return os.RemoveAll(args[2])
	}
	return nil
}

// newTestApp returns an AuMc backed by a fake MSM, with HOME in a temp dir
func newTestApp(t *testing.T) (*AuMc, *fakeMSM, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	root := t.TempDir()
	template := filepath.Join(root, "template")
	writeTestFile(t, template, "motd=AU\nmsm-version=minecraft/1.0\npvp=true\n")

	fake := &fakeMSM{root: root}
	app := &AuMc{
		config: &config.Config{
			MSMPath:     root,
			OpUsernames: []string{"op1", "op2"},
			WorldConfig: config.WorldConfig{ServerPropertiesTemplate: template},
		},
		run: fake.run,
	}
	return app, fake, home
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestValidateWorldName(t *testing.T) {
	for _, name := range []string{"world1", "My_World-2", "allstars", "-x"} {
		if err := ValidateWorldName(name); err != nil {
			t.Errorf("ValidateWorldName(%q) = %v, want nil", name, err)
		}
	}
	for _, name := range []string{"", " ", ".", "..", "a/b", "../x", "a b", "a\n", "all", "server", "--help"} {
		if err := ValidateWorldName(name); err == nil {
			t.Errorf("ValidateWorldName(%q) = nil, want error", name)
		}
	}
}

func TestCreateNewWorld(t *testing.T) {
	app, fake, _ := newTestApp(t)
	if err := app.CreateNewWorld("alpha", "1_20", "1.20"); err != nil {
		t.Fatal(err)
	}

	server := filepath.Join(fake.root, "servers", "alpha")
	want := []string{
		"sudo msm server create alpha",
		"sudo msm alpha jar 1_20",
		"sudo msm alpha start",
		"sudo msm alpha op add op1",
		"sudo msm alpha op add op2",
		"sudo msm alpha stop now",
		"sudo msm alpha worlds ram world",
		"sudo chown -R minecraft " + server,
		"sudo chgrp -R minecraft " + server,
	}
	if !slices.Equal(fake.calls, want) {
		t.Errorf("calls:\n%s\nwant:\n%s", strings.Join(fake.calls, "\n"), strings.Join(want, "\n"))
	}
	if eula := readTestFile(t, filepath.Join(server, "eula.txt")); !strings.Contains(eula, "\neula=true") {
		t.Errorf("eula not accepted: %q", eula)
	}
	props := readTestFile(t, filepath.Join(server, "server.properties"))
	for _, line := range []string{"motd=Autism Up - alpha\n", "msm-version=minecraft/1.20\n", "pvp=true\n"} {
		if !strings.Contains(props, line) {
			t.Errorf("server.properties is missing %q:\n%s", line, props)
		}
	}
}

func TestCreateNewWorld_UsesBuiltInTemplate(t *testing.T) {
	app, fake, _ := newTestApp(t)
	app.config.WorldConfig.ServerPropertiesTemplate = ""
	if err := app.CreateNewWorld("alpha", "g", "1.20"); err != nil {
		t.Fatal(err)
	}
	props := readTestFile(t, filepath.Join(fake.root, "servers", "alpha", "server.properties"))
	for _, line := range []string{"motd=Autism Up - alpha\n", "white-list=true\n"} {
		if !strings.Contains(props, line) {
			t.Errorf("server.properties is missing %q", line)
		}
	}
}

func TestCreateNewWorld_RejectsBadInputBeforeRunning(t *testing.T) {
	tests := []struct {
		label, name, jargroup, version string
		change                         func(*config.Config)
	}{
		{"empty name", "", "g", "1", nil},
		{"no jargroup", "alpha", "", "1", nil},
		{"no version", "alpha", "g", "", nil},
		{"no msm_path", "alpha", "g", "1", func(c *config.Config) { c.MSMPath = "" }},
		{"missing template", "alpha", "g", "1", func(c *config.Config) { c.WorldConfig.ServerPropertiesTemplate = "/nope" }},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			app, fake, _ := newTestApp(t)
			if tt.change != nil {
				tt.change(app.config)
			}
			if err := app.CreateNewWorld(tt.name, tt.jargroup, tt.version); err == nil {
				t.Error("want error")
			}
			if len(fake.calls) != 0 {
				t.Errorf("ran commands: %v", fake.calls)
			}
		})
	}
}

func TestCreateNewWorld_ReportsServerThatDidNotStart(t *testing.T) {
	app, fake, _ := newTestApp(t)
	fake.failOn = "op add"
	if err := app.CreateNewWorld("alpha", "g", "1"); err == nil {
		t.Error("want error when operators cannot be added")
	}
	if !slices.Contains(fake.calls, "sudo msm alpha stop now") {
		t.Error("the remaining steps should still run")
	}
}

func TestDeleteWorld(t *testing.T) {
	app, fake, home := newTestApp(t)
	backups := filepath.Join(fake.root, "archives", "backups")
	writeTestFile(t, filepath.Join(fake.root, "servers", "alpha", "x"), "x")
	writeTestFile(t, filepath.Join(backups, "alpha", "2027-old.zip"), "old")
	writeTestFile(t, filepath.Join(backups, "beta", "keep.zip"), "beta")

	if err := app.DeleteWorld("alpha"); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, filepath.Join(home, "2026-01-02-03-04-05.zip")); got != "new" {
		t.Errorf("saved backup = %q, want the new one", got)
	}
	if dirExists(filepath.Join(backups, "alpha")) {
		t.Error("alpha's archives should be removed")
	}
	if !fileExists(filepath.Join(backups, "beta", "keep.zip")) {
		t.Error("beta's archives must be kept")
	}
}

func TestDeleteWorld_KeepsArchivesOnFailure(t *testing.T) {
	tests := []struct {
		label string
		setup func(t *testing.T, fake *fakeMSM, home string)
	}{
		{"backup command fails", func(_ *testing.T, f *fakeMSM, _ string) { f.failOn = " backup" }},
		{"no new backup", func(_ *testing.T, f *fakeMSM, _ string) { f.backupFails = true }},
		{"delete command fails", func(_ *testing.T, f *fakeMSM, _ string) { f.failOn = "server delete" }},
		{"delete declined", func(_ *testing.T, f *fakeMSM, _ string) { f.declineDelete = true }},
		{"backup name taken", func(t *testing.T, _ *fakeMSM, home string) {
			writeTestFile(t, filepath.Join(home, "2026-01-02-03-04-05.zip"), "other world")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			app, fake, home := newTestApp(t)
			old := filepath.Join(fake.root, "archives", "backups", "alpha", "old.zip")
			server := filepath.Join(fake.root, "servers", "alpha")
			writeTestFile(t, filepath.Join(server, "x"), "x")
			writeTestFile(t, old, "old")
			tt.setup(t, fake, home)

			if err := app.DeleteWorld("alpha"); err == nil {
				t.Error("want error")
			}
			if !fileExists(old) || !dirExists(server) {
				t.Error("the world and its old backups must be kept")
			}
		})
	}
}

func TestDeleteWorld_RejectsBadInputBeforeRunning(t *testing.T) {
	app, fake, _ := newTestApp(t)
	for _, name := range []string{"", "..", "all", "missing"} {
		if err := app.DeleteWorld(name); err == nil {
			t.Errorf("DeleteWorld(%q) = nil, want error", name)
		}
	}
	app.config.MSMPath = ""
	if err := app.DeleteWorld("alpha"); err == nil {
		t.Error("want error for empty msm_path")
	}
	if len(fake.calls) != 0 {
		t.Errorf("ran commands: %v", fake.calls)
	}
}
