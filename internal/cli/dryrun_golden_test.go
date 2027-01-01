// Copyright 2026 johnnyrobot and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/johnnyrobot/canvas-pp-cli/internal/cliutil"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// The CLI sets a process-wide override in PersistentPreRunE.
func fixtureHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	restore, err := cliutil.SetHomeOverride(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(restore)
	return home
}

func TestEndpointDryRunGolden(t *testing.T) {
	t.Setenv("CANVAS_API_TOKEN", "test-token-0000")
	t.Setenv("CANVAS_BASE_URL", "http://canvas.invalid")
	home := fixtureHome(t)
	positional := regexp.MustCompile("<[^>]+>")
	var g goldenOutput
	var total, successes int
	root := RootCmd()
	walkGoldenCommands(root, func(c *cobra.Command) {
		if _, ok := c.Annotations["pp:endpoint"]; !ok {
			return
		}
		path := strings.TrimPrefix(c.CommandPath(), root.Name()+" ")
		args := strings.Fields(path)
		for i := range positional.FindAllString(c.Use, -1) {
			args = append(args, strconv.Itoa(i+1))
		}
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if f.Name == "stdin" {
				return
			}
			arg := "--" + f.Name
			switch f.Value.Type() {
			case "string":
				arg += "=true"
			case "int":
				arg += "=7"
			case "float64":
				arg += "=1.5"
			case "bool": // Presence enables the flag.
			default:
				t.Fatalf("%s: unsupported flag type for %s: %s", path, arg, f.Value.Type())
			}
			args = append(args, arg)
		})
		args = append(args, "--dry-run", "--agent", "--home", home)
		stdout, stderr, code := runCLI(t, args...)
		total++
		if code == 0 {
			successes++
		} else if path != "assignments bulk-update" || code != 2 {
			t.Fatalf("%s: exit %d: %s %s", path, code, stdout, stderr)
		}
		g.record(t, map[string]any{"path": path, "code": code, "stdout": stdout, "stderr": stderr})
	})
	if total != 1042 || successes != 1041 {
		t.Fatalf("got %d endpoints and %d successes, want 1042 and 1041", total, successes)
	}
	g.check(t, "dryrun")
}
