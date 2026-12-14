// Command bc is the beams-contrib CLI.
package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/hugoshaka/beams-contrib/pkg/config"
)

type command struct {
	help string
	run  func(cfg config.Config, args []string) error
}

var commands = map[string]command{}

// register is called from init() in each file so subcommands stay self-contained.
func register(name, help string, run func(cfg config.Config, args []string) error) {
	commands[name] = command{help, run}
}

// beamsCluster returns the configured beams cluster, or an error if unset.
func beamsCluster(cfg config.Config) (string, error) {
	if cfg.DefaultBeamCluster == "" {
		return "", errors.New("default-beam-cluster is not set, run: bc config edit")
	}
	return cfg.DefaultBeamCluster, nil
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: bc <command> [args]")
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		fmt.Fprintf(os.Stderr, "  %-12s %s\n", name, commands[name].help)
	}
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	c, ok := commands[os.Args[1]]
	if !ok {
		usage()
		os.Exit(2)
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "bc: load config:", err)
		os.Exit(1)
	}
	if err := c.run(cfg, os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "bc:", err)
		os.Exit(1)
	}
}
