package main

import (
	"errors"
	"flag"
	"fmt"

	push_code "github.com/hugoshaka/beams-contrib/pkg/git"
)

const gitUsage = "usage: bc git push --proxy=<beams-proxy> [--base=<ref>] [--target=<ref>] <beam>"

func init() {
	register("git", "push code to a beam", func(args []string) error {
		if len(args) == 0 || args[0] != "push" {
			return errors.New(gitUsage)
		}
		fs := flag.NewFlagSet("git push", flag.ContinueOnError)
		// Required because it also builds the beam's ssh host.
		proxy := fs.String("proxy", "", "beams cluster proxy (required)")
		// origin/HEAD follows the remote default branch, so it works for master and main repos.
		base := fs.String("base", "origin/HEAD", "commits reachable from this ref are not pushed")
		target := fs.String("target", "HEAD", "ref to push")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 || *proxy == "" {
			return errors.New(gitUsage)
		}
		path, err := push_code.ShallowPush(*base, *target, fs.Arg(0), *proxy)
		if err != nil {
			return err
		}
		fmt.Println(path)
		return nil
	})
}
