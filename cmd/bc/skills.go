package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/hugoshaka/beams-contrib/pkg/beams"
	"github.com/hugoshaka/beams-contrib/pkg/skills"
)

const skillsUsage = `usage:
  bc skills write [--path=<skills-dir>] [skills...]
  bc skills inject [--proxy=<beams-proxy>] <beam>`

func init() {
	register("skills", "manage agent skills", runSkills)
}

func runSkills(args []string) error {
	if len(args) == 0 {
		return errors.New(skillsUsage)
	}
	switch args[0] {
	case "write":
		return skillsWrite(args[1:])
	case "inject":
		return skillsInject(args[1:])
	}
	return errors.New(skillsUsage)
}

func skillsWrite(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("skills write", flag.ContinueOnError)
	path := fs.String("path", filepath.Join(home, ".agents", "skills"), "skills directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return writeSkills(*path, fs.Args())
}

func skillsInject(args []string) error {
	fs := flag.NewFlagSet("skills inject", flag.ContinueOnError)
	proxy := fs.String("proxy", "", "beams cluster proxy, defaults to the current tsh profile")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New(skillsUsage)
	}
	beam := fs.Arg(0)
	if _, err := beams.Get(*proxy, beam); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "bc-skills-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := writeSkills(tmp, nil); err != nil {
		return err
	}
	return beams.CopyDir(*proxy, beam, tmp, "$HOME/.agents/skills")
}

// writeSkills writes all skills when names is empty.
func writeSkills(dir string, names []string) error {
	all := skills.Output()
	if len(names) == 0 {
		names = slices.Sorted(maps.Keys(all))
	}
	// Validate everything first so a typo does not leave a partial write.
	for _, n := range names {
		if _, ok := all[n]; !ok {
			return fmt.Errorf("unknown skill %q", n)
		}
	}
	for _, n := range names {
		if err := all[n].Write(dir); err != nil {
			return err
		}
		fmt.Println(n)
	}
	return nil
}
