// Command bc is the beams-contrib CLI.
package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
)

type command struct {
	help string
	run  func(args []string) error
}

var commands = map[string]command{}

// register is called from init() in each file so subcommands stay self-contained.
func register(name, help string, run func(args []string) error) {
	commands[name] = command{help, run}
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
	if err := c.run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "bc:", err)
		os.Exit(1)
	}
}
