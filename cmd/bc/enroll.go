package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/hugoshaka/beams-contrib/pkg/config"
	"github.com/hugoshaka/beams-contrib/pkg/enroll"
)

const enrollUsage = `usage:
  bc enroll node script  Print a sh script that joins a host as an SSH node.
  bc enroll node aws     Print EC2 cloud-init user-data.
  bc enroll node gcp     Print a GCE startup script.`

func init() {
	register("enroll", "enroll hosts into the beams cluster", func(cfg config.Config, args []string) error {
		if len(args) != 2 || args[0] != "node" {
			return errors.New(enrollUsage)
		}
		var content, help string
		var err error
		switch args[1] {
		case "script":
			content, err = enroll.EnrollNode(cfg)
		case "aws":
			content, help, err = enroll.EnrollNodeAWS(cfg)
		case "gcp":
			content, help, err = enroll.EnrollNodeGCP(cfg)
		default:
			return errors.New(enrollUsage)
		}
		if err != nil {
			return err
		}
		// Content on stdout so it can be redirected to a file; help stays on the terminal.
		fmt.Print(content)
		if help != "" {
			fmt.Println("\nInstructions:")
			fmt.Fprintln(os.Stderr, help)
		}
		return nil
	})
}
