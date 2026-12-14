package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/hugoshaka/beams-contrib/pkg/config"
	push_code "github.com/hugoshaka/beams-contrib/pkg/git"
)

const gitUsage = "usage: bc git push [--base=<ref>] [--target=<ref>] <beam>"

func init() {
	register("git", "push code to a beam", func(cfg config.Config, args []string) error {
		if len(args) == 0 || args[0] != "push" {
			return errors.New(gitUsage)
		}
		fs := flag.NewFlagSet("git push", flag.ContinueOnError)
		// origin/HEAD follows the remote default branch, so it works for master and main repos.
		base := fs.String("base", "origin/HEAD", "commits reachable from this ref are not pushed")
		target := fs.String("target", "HEAD", "ref to push")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return errors.New(gitUsage)
		}
		// Required because it also builds the beam's ssh host.
		cluster, err := beamsCluster(cfg)
		if err != nil {
			return err
		}
		path, err := push_code.ShallowPush(*base, *target, fs.Arg(0), cluster)
		if err != nil {
			return err
		}
		fmt.Println(path)
		return nil
	})
}
