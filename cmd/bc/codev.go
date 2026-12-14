package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/hugoshaka/beams-contrib/pkg/codev"
	"github.com/hugoshaka/beams-contrib/pkg/codev/docker"
	"github.com/hugoshaka/beams-contrib/pkg/config"
)

const defaultImage = "teleport.dev/beams-codev:latest"

const codevUsage = `usage:
  bc codev run [--image=<image>] <name>  Create a co-dev container that joins the cluster as an SSH node.
  bc codev build <source> [target]       Install Teleport on source and tag it as target (default: ` + defaultImage + `).
  bc codev ls [-q]                       List co-dev containers.
  bc codev rm <name>...                  Remove a co-dev container, even if running.
  bc codev stop <name>                   Stop a co-dev container.
  bc codev start <name>                  Start a stopped co-dev container.`

func init() {
	register("codev", "manage co-dev containers", runCodev)
}

func runCodev(cfg config.Config, args []string) error {
	if len(args) == 0 {
		return errors.New(codevUsage)
	}
	rt, err := docker.New()
	if err != nil {
		return err
	}
	ctx := context.Background()
	fs := flag.NewFlagSet("codev "+args[0], flag.ContinueOnError)
	image := fs.String("image", defaultImage, "codev image (run only)")
	quiet := fs.Bool("q", false, "only print names (ls only)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	names := fs.Args()

	switch {
	case args[0] == "run" && len(names) == 1:
		cluster, err := beamsCluster(cfg)
		if err != nil {
			return err
		}
		_, err = codev.Bootstrap(ctx, rt, cluster, names[0], *image)
		return err
	case args[0] == "build" && (len(names) == 1 || len(names) == 2):
		cluster, err := beamsCluster(cfg)
		if err != nil {
			return err
		}
		target := defaultImage
		if len(names) == 2 {
			target = names[1]
		}
		return rt.Build(ctx, cluster, names[0], target)
	case args[0] == "ls" && len(names) == 0:
		return codevList(ctx, rt, *quiet)
	case args[0] == "rm":
		// No names is a no-op so "bc codev ls -q | xargs bc codev rm" works when nothing exists.
		var errs []error
		for _, n := range names {
			if err := rt.Remove(ctx, codev.Instance{Name: n}); err != nil {
				errs = append(errs, err)
				continue
			}
			fmt.Println(n)
		}
		return errors.Join(errs...)
	case args[0] == "stop" && len(names) == 1:
		_, err := rt.Stop(ctx, codev.Instance{Name: names[0]})
		return err
	case args[0] == "start" && len(names) == 1:
		_, err := rt.Start(ctx, codev.Instance{Name: names[0]})
		return err
	}
	return errors.New(codevUsage)
}

func codevList(ctx context.Context, rt codev.Runtime, quiet bool) error {
	instances, err := rt.List(ctx)
	if err != nil {
		return err
	}
	if quiet {
		for _, i := range instances {
			fmt.Println(i.Name)
		}
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tRUNNING\tRUNTIME\tCREATED")
	for _, i := range instances {
		fmt.Fprintf(w, "%s\t%t\t%s\t%s\n", i.Name, i.Running, i.Runtime, i.Created.Format(time.DateTime))
	}
	return w.Flush()
}
