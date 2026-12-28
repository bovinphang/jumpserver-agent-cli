package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type label struct{ zh, en string }

func (l label) text(zh bool) string {
	if zh {
		return l.zh
	}
	return l.en
}

func chinese(cmd *cobra.Command) bool {
	lang, _ := cmd.Flags().GetString("lang")
	if !cmd.Flags().Changed("lang") {
		lang = os.Getenv("JSA_LANG")
	}
	if lang == "" || lang == "auto" {
		lang = systemLanguage()
	}
	lang = strings.ToLower(lang)
	return lang == "zh" || strings.HasPrefix(lang, "zh-") || strings.HasPrefix(lang, "zh_") || strings.HasPrefix(lang, "zh.")
}

var sections = []struct {
	title label
	names string
}{
	{label{"配置与认证", "Setup and authentication"}, "init auth ssh"},
	{label{"资产与运维", "Assets and operations"}, "asset session inspect exec task policy"},
	{label{"Agent 接入", "Agent integration"}, "mcp skill schema"},
	{label{"CLI 管理", "CLI management"}, "daemon doctor update completion help"},
}

func configureHelp(root *cobra.Command) {
	root.SetHelpFunc(renderHelp)
	// Cobra uses Short for shell completion descriptions as well.
	zh := chinese(root)
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		if l, ok := descriptions[c.CommandPath()]; ok {
			c.Short = l.text(zh)
		}
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(root)
}

func renderHelp(c *cobra.Command, _ []string) {
	zh := chinese(c)
	tr := func(cn, en string) string { return label{cn, en}.text(zh) }
	w := c.OutOrStdout()
	title := func(cn, en string) { fmt.Fprintf(w, "\n%s:\n", tr(cn, en)) }
	path := c.CommandPath()
	fmt.Fprintln(w, descriptions[path].text(zh))
	if c == c.Root() {
		title("快速开始", "Quick start")
		for _, name := range []string{"init", "asset list", "doctor"} {
			fmt.Fprintf(w, "  %-22s %s\n", "jsa "+name, descriptions["jsa "+name].text(zh))
		}
		fmt.Fprintf(w, "  %-22s %s\n", "jsa inspect --help", tr("查看可用巡检项目", "Browse available checks"))
	}
	title("用法", "Usage")
	usage := c.UseLine()
	if c.HasSubCommands() {
		usage = path + " " + tr("<命令>", "<command>")
		if c == c.Root() {
			usage += tr(" [子命令]", " [subcommand]")
		}
		usage += " [flags]"
	}
	if zh {
		usage = strings.NewReplacer("[flags]", "[选项]", "[command]", "[命令]").Replace(usage)
	} else {
		usage = strings.NewReplacer("其他资产", "more-assets", "资产", "asset", "任务ID", "task-id", "关键词", "keyword", "文件", "file").Replace(usage)
	}
	fmt.Fprintln(w, "  "+usage)
	row := func(child *cobra.Command) {
		fmt.Fprintf(w, "  %-14s %s\n", child.Name(), descriptions[child.CommandPath()].text(zh))
	}
	if c == c.Root() {
		children := make(map[string]*cobra.Command)
		for _, child := range c.Commands() {
			children[child.Name()] = child
		}
		for _, section := range sections {
			title(section.title.zh, section.title.en)
			for _, name := range strings.Fields(section.names) {
				if child := children[name]; child != nil && !child.Hidden {
					row(child)
				}
			}
		}
	} else if c.HasSubCommands() {
		title("可用命令", "Available commands")
		for _, child := range c.Commands() {
			if !child.Hidden {
				row(child)
			}
		}
	}
	if example := examples[path]; example != "" {
		title("示例", "Examples")
		fmt.Fprintln(w, "  "+example)
	}
	c.InitDefaultHelpFlag()
	printFlags(w, c.LocalFlags(), zh, tr("选项", "Flags"))
	printFlags(w, c.InheritedFlags(), zh, tr("全局选项", "Global flags"))
	if c.HasSubCommands() {
		fmt.Fprintf(w, tr("\n使用 %s <命令> --help 查看详细用法。\n", "\nUse %s <command> --help for details.\n"), path)
	}
}

func printFlags(w io.Writer, fs *pflag.FlagSet, zh bool, heading string) {
	if !fs.HasAvailableFlags() {
		return
	}
	fmt.Fprintf(w, "\n%s:\n", heading)
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		name := "    --" + f.Name
		if f.Shorthand != "" {
			name = "-" + f.Shorthand + ", --" + f.Name
		}
		if t := f.Value.Type(); t != "bool" {
			name += " " + t
		}
		usage := f.Usage
		if l, ok := flagLabels[f.Name]; ok {
			usage = l.text(zh)
		} else if !zh {
			usage = englishFlags[f.Name]
			if f.Name == "auth" && f.DefValue == "agent" {
				usage = "SSH authentication: agent/password/token/api"
			}
		}
		if f.Name != "lang" && f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0s" && f.DefValue != "[]" {
			usage += " (" + label{"默认 ", "default "}.text(zh) + f.DefValue + ")"
		}
		fmt.Fprintf(w, "  %-28s %s\n", name, usage)
	})
}

var examples = map[string]string{
	"jsa asset":           "jsa asset list",
	"jsa asset search":    "jsa asset search web",
	"jsa session":         "jsa session list",
	"jsa task":            "jsa task status TASK_ID",
	"jsa task verify":     "jsa task verify TASK_ID",
	"jsa task resume":     "jsa task resume TASK_ID",
	"jsa exec":            "jsa exec web01 -c \"uptime\"",
	"jsa inspect":         "jsa inspect cpu web01",
	"jsa inspect service": "jsa inspect service web01 --service nginx",
	"jsa policy":          "jsa policy get web01",
	"jsa auth":            "jsa auth status",
	"jsa skill":           "jsa skill list",
	"jsa mcp":             "jsa mcp status --client codex",
	"jsa daemon":          "jsa daemon status",
	"jsa update":          "jsa update --check",
	"jsa completion":      "jsa completion powershell",
	"jsa ssh":             "jsa ssh trust",
}
