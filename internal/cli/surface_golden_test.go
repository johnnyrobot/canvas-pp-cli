// Copyright 2026 johnnyrobot and contributors. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var updateGolden = flag.Bool("update", false, "rewrite golden files")

func walkGoldenCommands(cmd *cobra.Command, visit func(*cobra.Command)) {
	visit(cmd)
	children := slices.Clone(cmd.Commands())
	slices.SortFunc(children, func(a, b *cobra.Command) int { return strings.Compare(a.Name(), b.Name()) })
	for _, child := range children {
		walkGoldenCommands(child, visit)
	}
}

type goldenOutput struct{ bytes.Buffer }

func (g *goldenOutput) record(t *testing.T, row any) {
	t.Helper()
	if err := json.NewEncoder(g).Encode(row); err != nil {
		t.Fatal(err)
	}
}

func (g *goldenOutput) check(t *testing.T, name string) {
	t.Helper()
	path := "testdata/" + name + ".golden.jsonl"
	if *updateGolden {
		if err := os.WriteFile(path, g.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := g.Bytes()
	for line := 1; len(want) > 0 || len(got) > 0; line++ {
		w, wr, wn := bytes.Cut(want, []byte("\n"))
		a, ar, an := bytes.Cut(got, []byte("\n"))
		if !bytes.Equal(w, a) || wn != an {
			t.Fatalf("%s:%d\nwant %s (newline %t)\n got %s (newline %t)", path, line, w, wn, a, an)
		}
		want, got = wr, ar
	}
}

func TestCommandSurfaceGolden(t *testing.T) {
	type localFlag struct {
		Name      string `json:"name"`
		Shorthand string `json:"shorthand"`
		Type      string `json:"type"`
		Default   string `json:"default"`
		Usage     string `json:"usage"`
	}
	var g goldenOutput
	walkGoldenCommands(RootCmd(), func(c *cobra.Command) {
		var flags []localFlag
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			flags = append(flags, localFlag{f.Name, f.Shorthand, f.Value.Type(), f.DefValue, f.Usage})
		})
		slices.SortFunc(flags, func(a, b localFlag) int { return strings.Compare(a.Name, b.Name) })
		g.record(t, map[string]any{
			"path": c.CommandPath(), "use": c.Use, "short": c.Short, "long": c.Long,
			"example": c.Example, "hidden": c.Hidden, "aliases": c.Aliases,
			"annotations": c.Annotations, "flags": flags,
		})
	})
	g.check(t, "surface")
}
