package minecraft

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AutismUp/aumc_tools/internal/config"
)

type exitError int

func (e exitError) Error() string { return fmt.Sprintf("exit status %d", int(e)) }
func (e exitError) ExitCode() int { return int(e) }

// newJarApp returns an AuMc whose commands are recorded without the repo path,
// and answered by the respond function
func newJarApp(t *testing.T, respond func(call string) error) (*AuMc, *[]string) {
	t.Helper()
	root := t.TempDir()
	calls := &[]string{}
	app := &AuMc{config: &config.Config{
		MSMPath: filepath.Join(root, "msm"),
		BuildConfig: config.BuildConfig{
			BuildDirectory:   filepath.Join(root, "build"),
			JarGitRepo:       filepath.Join(root, "repo"),
			MinecraftVersion: "1.20.1",
			TempFolders:      []string{"work"},
			TempFiles:        []string{"BuildTools.log.txt"},
			DeleteSpigotJars: true,
		},
	}}
	app.run = func(name string, args ...string) error {
		call := strings.Join(append([]string{name}, args...), " ")
		call = strings.ReplaceAll(call, "-C "+app.config.BuildConfig.JarGitRepo+" ", "")
		*calls = append(*calls, call)
		return respond(call)
	}
	writeTestFile(t, filepath.Join(root, "build", "BuildTools.jar"), "tools")
	return app, calls
}

// chdir changes directory for one test (t.Chdir needs Go 1.24)
func chdir(t *testing.T, dir string) {
	t.Helper()
	original, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Error(err)
		}
	})
}

func TestBuildNewJar(t *testing.T) {
	var build string
	app, calls := newJarApp(t, func(string) error {
		return os.WriteFile(filepath.Join(build, "spigot-1.20.1.jar"), []byte("new"), 0644)
	})
	build = app.config.BuildConfig.BuildDirectory
	writeTestFile(t, filepath.Join(build, "work", "x"), "x")
	writeTestFile(t, filepath.Join(build, "BuildTools.log.txt"), "x")
	writeTestFile(t, filepath.Join(build, "spigot-1.19.jar"), "old")

	if err := app.BuildNewJar(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"java -jar BuildTools.jar --rev 1.20.1"}; !slices.Equal(*calls, want) {
		t.Errorf("calls = %v, want %v", *calls, want)
	}
	for _, name := range []string{"work", "BuildTools.log.txt", "spigot-1.19.jar"} {
		if _, err := os.Stat(filepath.Join(build, name)); !os.IsNotExist(err) {
			t.Errorf("%s should have been removed", name)
		}
	}
	jars := filepath.Join(app.config.BuildConfig.JarGitRepo, "jars")
	if got := readTestFile(t, filepath.Join(jars, "spigot-1.20.1.jar")); got != "new" {
		t.Errorf("copied jar = %q", got)
	}
}

func TestBuildNewJar_UnsafeConfigDeletesNothing(t *testing.T) {
	tests := map[string]func(*config.BuildConfig){
		"empty build directory":    func(c *config.BuildConfig) { c.BuildDirectory = "" },
		"relative build directory": func(c *config.BuildConfig) { c.BuildDirectory = "." },
		"empty temp folder":        func(c *config.BuildConfig) { c.TempFolders = []string{"work", ""} },
		"parent temp folder":       func(c *config.BuildConfig) { c.TempFolders = []string{"work", "../repo"} },
		"absolute temp file":       func(c *config.BuildConfig) { c.TempFiles = []string{"/etc/hosts"} },
		"empty version":            func(c *config.BuildConfig) { c.MinecraftVersion = "" },
		"empty git repo":           func(c *config.BuildConfig) { c.JarGitRepo = "" },
	}
	for label, change := range tests {
		t.Run(label, func(t *testing.T) {
			app, calls := newJarApp(t, func(string) error { return nil })
			keep := filepath.Join(app.config.BuildConfig.BuildDirectory, "work", "x")
			writeTestFile(t, keep, "x")
			chdir(t, app.config.BuildConfig.BuildDirectory)
			change(&app.config.BuildConfig)

			if err := app.BuildNewJar(); err == nil {
				t.Error("want error")
			}
			if !fileExists(keep) || len(*calls) != 0 {
				t.Errorf("nothing should be deleted or run; calls: %v", *calls)
			}
		})
	}
}

func TestJargroupName(t *testing.T) {
	for filename, want := range map[string]string{
		"spigot-1.20.1.jar":     "1_20_1",
		"spigot-1.21-pre1.jar":  "1_21_pre1",
		"craftbukkit-1.8.8.jar": "craftbukkit_1_8_8",
	} {
		if got, err := jargroupName(filename); err != nil || got != want {
			t.Errorf("jargroupName(%q) = %q, %v; want %q", filename, got, err, want)
		}
	}
	for _, filename := range []string{"", "spigot-1.20.1", "../spigot-1.jar", "jars/spigot-1.jar", "-f.jar", "server.jar", "spigot-.jar", "a b.jar"} {
		if got, err := jargroupName(filename); err == nil {
			t.Errorf("jargroupName(%q) = %q, want error", filename, got)
		}
	}
}

func TestPublishNewJar(t *testing.T) {
	tests := []struct {
		label, filename string
		jar             string // the file present in the repo
		downloaded      string // the content MSM saves; empty means the download failed
		exits           map[string]int
		wantErr         string
		wantLast        string // the last command that should run
	}{
		{label: "configured version", jar: "spigot-1.20.1.jar", downloaded: "new", exits: map[string]int{"git diff": 1}, wantLast: "sudo msm jargroup getlatest 1_20_1"},
		{label: "named file", filename: "spigot-1.21.jar", jar: "spigot-1.21.jar", downloaded: "new", exits: map[string]int{"git diff": 1}, wantLast: "sudo msm jargroup getlatest 1_21"},
		{label: "already committed", jar: "spigot-1.20.1.jar", downloaded: "new", exits: map[string]int{"git commit": 1}, wantLast: "sudo msm jargroup getlatest 1_20_1"},
		{label: "jargroup exists", jar: "spigot-1.20.1.jar", downloaded: "new", exits: map[string]int{"sudo msm jargroup create": 71}, wantLast: "sudo msm jargroup getlatest 1_20_1"},
		{label: "jargroup create fails", jar: "spigot-1.20.1.jar", exits: map[string]int{"sudo msm jargroup create": 70}, wantErr: "create jargroup", wantLast: "sudo msm jargroup create 1_20_1 https://github.com/thehatchcloud/minecraft_jars/raw/master/jars/spigot-1.20.1.jar"},
		{label: "commit fails", jar: "spigot-1.20.1.jar", exits: map[string]int{"git diff": 1, "git commit": 128}, wantErr: "git commit", wantLast: "git commit -m New Minecraft jar added via script -- jars/spigot-1.20.1.jar"},
		{label: "push fails", jar: "spigot-1.20.1.jar", exits: map[string]int{"git push": 1}, wantErr: "git push", wantLast: "git push origin master"},
		{label: "download fails silently", jar: "spigot-1.20.1.jar", wantErr: "no downloaded jar", wantLast: "sudo msm jargroup getlatest 1_20_1"},
		{label: "download is stale", jar: "spigot-1.20.1.jar", downloaded: "old", wantErr: "different content", wantLast: "sudo msm jargroup getlatest 1_20_1"},
		{label: "file missing", filename: "spigot-1.21.jar", jar: "spigot-1.20.1.jar", wantErr: "not found"},
		{label: "path as filename", filename: "../x.jar", jar: "spigot-1.20.1.jar", wantErr: "invalid jar filename"},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			var app *AuMc
			app, calls := newJarApp(t, func(call string) error {
				for prefix, code := range tt.exits {
					if strings.HasPrefix(call, prefix) {
						return exitError(code)
					}
				}
				if group, ok := strings.CutPrefix(call, "sudo msm jargroup getlatest "); ok && tt.downloaded != "" {
					writeTestFile(t, filepath.Join(app.config.MSMPath, "jars", group, "2026-01-02-03-04-05-"+tt.jar), tt.downloaded)
				}
				return nil
			})
			writeTestFile(t, filepath.Join(app.config.BuildConfig.JarGitRepo, "jars", tt.jar), "new")

			err := app.PublishNewJar(tt.filename)
			if tt.wantErr == "" && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("err = %v, want it to contain %q", err, tt.wantErr)
			}
			last := ""
			if len(*calls) > 0 {
				last = (*calls)[len(*calls)-1]
			}
			if last != tt.wantLast {
				t.Errorf("last command = %q, want %q", last, tt.wantLast)
			}
		})
	}
}
