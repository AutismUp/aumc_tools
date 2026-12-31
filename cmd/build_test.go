package cmd

import (
	"io"
	"slices"
	"testing"
)

type fakeJars struct{ calls []string }

func (f *fakeJars) BuildNewJar() error {
	f.calls = append(f.calls, "build")
	return nil
}

func (f *fakeJars) PublishNewJar(filename string) error {
	f.calls = append(f.calls, "publish "+filename)
	return nil
}

func TestJarCommands(t *testing.T) {
	tests := []struct {
		label   string
		args    []string
		want    []string
		wantErr bool
	}{
		{label: "build", args: []string{"build-new-jar"}, want: []string{"build"}},
		{label: "publish configured version", args: []string{"publish-new-jar"}, want: []string{"publish "}},
		{label: "publish named file", args: []string{"publish-new-jar", "--filename", "a.jar"}, want: []string{"publish a.jar"}},
		{label: "empty filename", args: []string{"publish-new-jar", "--filename", ""}, wantErr: true},
		{label: "filename without flag", args: []string{"publish-new-jar", "a.jar"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			fake := &fakeJars{}
			load := func() (jarManager, error) { return fake, nil }
			cmd := newBuildNewJarCmd(load)
			if tt.args[0] == "publish-new-jar" {
				cmd = newPublishNewJarCmd(load)
			}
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
