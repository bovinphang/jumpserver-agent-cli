package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func invokeCLI(t *testing.T, code int, args ...string) string {
	t.Helper()
	var out, err bytes.Buffer
	if got := Run(t.Context(), args, "1.2.3", &out, &err); got != code {
		t.Fatalf("%v: exit %d: %s %s", args, got, out.String(), err.String())
	}
	return out.String()
}

func TestLocalizedTree(t *testing.T) {
	t.Setenv("JSA_LANG", "zh")
	root := (&app{ctx: t.Context(), err: io.Discard}).root()
	root.InitDefaultCompletionCmd()
	root.InitDefaultHelpCmd()
	configureHelp(root)
	var leaves int
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Hidden {
			return
		}
		path := c.CommandPath()
		if !c.HasSubCommands() {
			leaves++
		}
		if d := descriptions[path]; d.en == "" || d.zh == "" {
			t.Errorf("missing translation: %s", path)
		}
		args := strings.Fields(path)[1:]
		for _, lang := range []string{"zh", "en"} {
			flags := append([]string{"--lang", lang}, args...)
			out := invokeCLI(t, 0, append(flags, "-h")...)
			if !strings.Contains(out, descriptions[path].text(lang == "zh")) || strings.Contains(out, "--sync-only") || strings.Contains(out, "daemon serve") {
				t.Errorf("%s: %s", path, out)
			}
			if lang == "en" && strings.IndexFunc(out, func(r rune) bool { return unicode.Is(unicode.Han, r) }) >= 0 {
				t.Errorf("%s: %s", path, out)
			}
			if (path == "jsa skill list" || path == "jsa mcp status") && strings.Contains(out, "--apply") {
				t.Error(out)
			}
		}
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if !f.Hidden && englishFlags[f.Name] == "" && flagLabels[f.Name].en == "" {
				t.Errorf("missing flag: %s %s", path, f.Name)
			}
		})
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(root)
	if len(root.Commands()) != 17 || leaves != 56 {
		t.Errorf("commands %d leaves %d", len(root.Commands()), leaves)
	}
	var schema struct{ Data []string }
	if json.Unmarshal([]byte(invokeCLI(t, 0, "schema", "-j")), &schema) != nil || len(schema.Data) != leaves {
		t.Fatal(schema)
	}
}

func TestLanguageAndVersion(t *testing.T) {
	t.Setenv("JSA_LANG", "en")
	cfg := filepath.Join(t.TempDir(), "broken.yaml")
	if err := os.WriteFile(cfg, []byte("invalid: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(invokeCLI(t, 0, "--config", cfg, "-h"), "Quick start") {
		t.Fatal("environment language")
	}
	if !strings.Contains(invokeCLI(t, 0, "--config", cfg, "help", "task", "--lang", "zh"), "验证") {
		t.Fatal("explicit language")
	}
	if invokeCLI(t, 0, "help", "asset") != invokeCLI(t, 0, "asset", "--help") {
		t.Fatal("help forms differ")
	}
	if invokeCLI(t, 0, "--config", cfg, "-v") != "jsa 1.2.3\n" {
		t.Fatal("version")
	}
	for _, args := range [][]string{{"-v", "-j"}, {"--json", "--version"}, {"-j", "-v", "-t", "1s", "-q"}} {
		var result struct{ Data string }
		if json.Unmarshal([]byte(invokeCLI(t, 0, args...)), &result) != nil || result.Data != "jsa 1.2.3" {
			t.Fatal(args)
		}
	}
	for _, args := range []string{"version", "version -h", "assets -h", "auth verify --help", "assets list", "sessions list", "tasks list", "skills list", "auth verify abc", "asset list -v", "--invalid", "exec a -c id -f missing"} {
		if !json.Valid([]byte(invokeCLI(t, 2, append(strings.Fields(args), "-j")...))) {
			t.Error(args)
		}
	}
	if out := invokeCLI(t, 2, "--config", "-j", "unknown"); out != "" {
		t.Error(out)
	}
}

func TestCompletionSurface(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		script := invokeCLI(t, 0, "completion", shell)
		if !strings.Contains(script, "jsa") || strings.Contains(script, "--sync-only") {
			t.Error(shell)
		}
	}
	for _, tc := range []struct{ prefix, want, removed string }{
		{"", "asset", "assets"}, {"task", "verify", "serve"}, {"auth", "login", "verify"}, {"daemon", "status", "serve"},
	} {
		output := invokeCLI(t, 0, append(append([]string{"__completeNoDesc"}, strings.Fields(tc.prefix)...), "")...)
		lines := "\n" + output
		if !strings.Contains(lines, "\n"+tc.want+"\n") || strings.Contains(lines, "\n"+tc.removed+"\n") {
			t.Errorf("%q: %s", tc.prefix, output)
		}
	}
}
