package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadFromPath_AllSettings(t *testing.T) {
	path := writeConfig(t, `{
		"msm_path": "/srv/msm",
		"op_usernames": ["admin1", "admin2"],
		"build_config": {
			"build_directory": "/home/user/build",
			"temp_folders": ["work"],
			"temp_files": [],
			"minecraft_version": "1.20.1",
			"delete_spigot_jars": false,
			"jar_git_repo": "/home/user/jars"
		},
		"world_config": {
			"server_properties_template": "/home/user/template",
			"jargroup": "1_20_1",
			"minecraft_version": "1.20.1",
			"world_names": ["world1", "world2"]
		}
	}`)
	want := &Config{
		MSMPath:     "/srv/msm",
		OpUsernames: []string{"admin1", "admin2"},
		BuildConfig: BuildConfig{
			BuildDirectory:   "/home/user/build",
			TempFolders:      []string{"work"},
			TempFiles:        []string{},
			MinecraftVersion: "1.20.1",
			JarGitRepo:       "/home/user/jars",
		},
		WorldConfig: WorldConfig{
			ServerPropertiesTemplate: "/home/user/template",
			Jargroup:                 "1_20_1",
			MinecraftVersion:         "1.20.1",
			WorldNames:               []string{"world1", "world2"},
		},
	}

	got, warnings, err := LoadFromPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	if missing := got.Missing(); len(missing) != 0 {
		t.Errorf("Missing() = %v", missing)
	}
}

func TestLoadFromPath_Defaults(t *testing.T) {
	for _, content := range []string{`{}`, `{"msm_path": "", "build_config": {}}`} {
		got, _, err := LoadFromPath(writeConfig(t, content))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, Default()) {
			t.Errorf("%s: got %+v\nwant %+v", content, got, Default())
		}
	}
	if d := Default(); len(d.WorldConfig.WorldNames) != 0 || len(d.OpUsernames) != 0 {
		t.Error("defaults must not name any worlds or operators")
	}
}

func TestLoadFromPath_WarnsAboutUnknownSettings(t *testing.T) {
	_, warnings, err := LoadFromPath(writeConfig(t, `{"msm_pth": "/x", "build_config": {"jar_repo": "/y"}}`))
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(warnings, "\n")
	if len(warnings) != 2 || !strings.Contains(all, "msm_pth") || !strings.Contains(all, "build_config.jar_repo") {
		t.Errorf("warnings = %v", warnings)
	}
}

func TestLoadFromPath_Errors(t *testing.T) {
	broken := writeConfig(t, `{"msm_path": "/opt/msm",}`)
	if _, _, err := LoadFromPath(broken); err == nil || !strings.Contains(err.Error(), broken) || !strings.Contains(err.Error(), "not valid") {
		t.Errorf("broken JSON: err = %v", err)
	}
	if _, _, err := LoadFromPath(writeConfig(t, `{"build_config": "x"}`)); err == nil {
		t.Error("wrong type: want error")
	}
	if _, _, err := LoadFromPath(filepath.Join(t.TempDir(), "none.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file: err = %v", err)
	}
}

func TestCreateFiles(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	templatePath := filepath.Join(dir, "server.properties.template")

	created, kept, err := CreateFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(created, []string{configPath, templatePath}) || len(kept) != 0 {
		t.Errorf("created = %v, kept = %v", created, kept)
	}

	cfg, warnings, err := LoadFromPath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MSMPath != DefaultMSMPath || cfg.WorldConfig.ServerPropertiesTemplate != templatePath || len(warnings) != 0 {
		t.Errorf("cfg = %+v, warnings = %v", cfg, warnings)
	}
}

func TestCreateFiles_KeepsExistingFiles(t *testing.T) {
	configPath := writeConfig(t, `{"msm_path": "/mine"}`)
	templatePath := filepath.Join(filepath.Dir(configPath), "server.properties.template")

	created, kept, err := CreateFiles(filepath.Dir(configPath))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(created, []string{templatePath}) || !reflect.DeepEqual(kept, []string{configPath}) {
		t.Errorf("created = %v, kept = %v", created, kept)
	}
	if content, err := os.ReadFile(configPath); err != nil || string(content) != `{"msm_path": "/mine"}` {
		t.Errorf("config.json changed: %s, %v", content, err)
	}
}

func TestMissing(t *testing.T) {
	want := []string{
		"build_config.build_directory", "build_config.minecraft_version", "build_config.jar_git_repo",
		"world_config.jargroup", "world_config.minecraft_version",
	}
	if got := Default().Missing(); !reflect.DeepEqual(got, want) {
		t.Errorf("Missing() = %v, want %v", got, want)
	}
}
