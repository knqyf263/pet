package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/knqyf263/pet/path"
)

func TestLoadExpandsSnippetFileEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	for _, input := range []string{"$XDG_CONFIG_HOME/pet/snippet.toml", "${XDG_CONFIG_HOME}/pet/snippet.toml", "~/pet/snippet.toml"} {
		t.Run(input, func(t *testing.T) {
			configFile, err := path.NewAbsolutePath(filepath.Join(dir, "config.toml"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(configFile.Get(), []byte("[General]\nsnippetfile = '"+input+"'\n"), 0600); err != nil {
				t.Fatal(err)
			}
			var cfg Config
			if err := cfg.Load(configFile); err != nil {
				t.Fatal(err)
			}
			want := dir + "/pet/snippet.toml"
			if input[0] == '~' {
				want = input
			}
			if got := cfg.General.SnippetFile; got != want {
				t.Fatalf("SnippetFile = %q; want %q", got, want)
			}
		})
	}
}
