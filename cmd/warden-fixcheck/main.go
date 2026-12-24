// Command warden-fixcheck re-checks a pre-approved fix PR on its own, in the
// GitOps repo's workflow (Homelab ADR 0011 amendment 2026-12-23 (2)): the
// diff must change one value of one manifest, in a way a rule in the base
// branch's rules file allows. It reads files only and has no network access.
//
//	warden-fixcheck -rules <file> -path <repo path> -base <file> -head <file>
//
// Exit 0 prints "ok: …"; exit 1 prints "refused: <reason>"; exit 2 is a usage
// error.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Blacklotus89898/Warden/internal/fix"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout)) }

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("warden-fixcheck", flag.ContinueOnError)
	fs.SetOutput(out)
	rulesFile := fs.String("rules", "", "the rules file from the base branch")
	path := fs.String("path", "", "the changed file's path in the repo")
	baseFile := fs.String("base", "", "the file as it is on the base branch")
	headFile := fs.String("head", "", "the file as the PR changes it")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *rulesFile == "" || *path == "" || *baseFile == "" || *headFile == "" {
		_, _ = fmt.Fprintln(out, "usage: warden-fixcheck -rules <file> -path <repo path> -base <file> -head <file>")
		return 2
	}
	refuse := func(err error) int { _, _ = fmt.Fprintf(out, "refused: %v\n", err); return 1 }
	read := func(name string) ([]byte, error) { return os.ReadFile(name) } // #nosec G304 -- paths from the workflow
	rb, err := read(*rulesFile)
	if err != nil {
		return refuse(err)
	}
	rules, err := fix.ParseRules(rb)
	if err != nil {
		return refuse(err)
	}
	if !rules.Enabled {
		return refuse(fmt.Errorf("rules file has enabled: false"))
	}
	base, err := read(*baseFile)
	if err != nil {
		return refuse(err)
	}
	head, err := read(*headFile)
	if err != nil {
		return refuse(err)
	}
	p, err := fix.Check(rules, *path, base, head)
	if err != nil {
		return refuse(err)
	}
	_, _ = fmt.Fprintf(out, "ok: %s %s/%s %s → %s\n", p.Kind, p.Namespace, p.Workload, p.Old, p.New)
	return 0
}
