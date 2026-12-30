package cmd

import (
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/AutismUp/aumc_tools/internal/config"
)

type fakeWorlds struct {
	config config.WorldConfig
	calls  []string
	fail   string
}

func (f *fakeWorlds) record(call, name string) error {
	f.calls = append(f.calls, call)
	if name == f.fail {
		return errors.New("failed")
	}
	return nil
}

func (f *fakeWorlds) CreateNewWorld(name, jargroup, version string) error {
	return f.record("create "+name+" "+jargroup+" "+version, name)
}

func (f *fakeWorlds) DeleteWorld(name string) error { return f.record("delete "+name, name) }

func (f *fakeWorlds) GetWorldConfig() *config.WorldConfig { return &f.config }

func TestWorldCommands(t *testing.T) {
	tests := []struct {
		label   string
		worlds  []string
		fail    string
		args    []string
		want    []string
		wantErr bool
	}{
		{label: "create one", args: []string{"create-new-world", "-n", "a", "-j", "g", "-v", "1"}, want: []string{"create a g 1"}},
		{label: "create from config", worlds: []string{"a", "b"}, args: []string{"create-new-world", "--from-config"}, want: []string{"create a cg 9", "create b cg 9"}},
		{label: "delete one", args: []string{"delete-world", "--name", "a"}, want: []string{"delete a"}},
		{label: "Python flag spelling", worlds: []string{"a"}, args: []string{"delete-world", "--from_config"}, want: []string{"delete a"}},
		{label: "failure does not stop the rest", worlds: []string{"a", "b"}, fail: "a", args: []string{"delete-world", "--from-config"}, want: []string{"delete a", "delete b"}, wantErr: true},
		{label: "blank config entry runs nothing", worlds: []string{"a", ""}, args: []string{"delete-world", "--from-config"}, wantErr: true},
		{label: "no worlds in config", args: []string{"delete-world", "--from-config"}, wantErr: true},
		{label: "empty name", args: []string{"delete-world", "--name", ""}, wantErr: true},
		{label: "no flags", worlds: []string{"a"}, args: []string{"delete-world"}, wantErr: true},
		{label: "both flags", worlds: []string{"a"}, args: []string{"delete-world", "--name", "a", "--from-config"}, wantErr: true},
		{label: "stray argument", args: []string{"delete-world", "--name", "a", "b"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			fake := &fakeWorlds{fail: tt.fail, config: config.WorldConfig{WorldNames: tt.worlds, Jargroup: "cg", MinecraftVersion: "9"}}
			load := func() (worldManager, error) { return fake, nil }

			cmd := newDeleteWorldCmd(load)
			if tt.args[0] == "create-new-world" {
				cmd = newCreateNewWorldCmd(load)
			}
			cmd.SetGlobalNormalizationFunc(normalizeFlag)
			cmd.SetArgs(tt.args[1:])
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)

			if err := cmd.Execute(); (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(fake.calls, tt.want) {
				t.Errorf("calls = %v, want %v", fake.calls, tt.want)
			}
		})
	}
}
