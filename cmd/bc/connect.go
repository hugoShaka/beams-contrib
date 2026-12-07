package main

import (
	"errors"
	"fmt"

	"github.com/hugoshaka/beams-contrib/pkg/connect"
)

func init() {
	register("connect", "give a beam access to another cluster", func(args []string) error {
		if len(args) != 3 {
			return errors.New("usage: bc connect <beams-cluster> <target-cluster> <beam>")
		}
		identity, err := connect.Connect(args[0], args[1], args[2])
		if err != nil {
			return err
		}
		fmt.Printf("beam: %s\nidentity: %s\n", args[2], identity)
		return nil
	})
}
