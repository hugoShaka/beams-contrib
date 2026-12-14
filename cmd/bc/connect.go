package main

import (
	"errors"
	"fmt"

	"github.com/hugoshaka/beams-contrib/pkg/config"
	"github.com/hugoshaka/beams-contrib/pkg/connect"
)

func init() {
	register("connect", "give a beam access to another cluster", func(cfg config.Config, args []string) error {
		if len(args) != 2 {
			return errors.New("usage: bc connect <target-cluster> <beam>")
		}
		cluster, err := beamsCluster(cfg)
		if err != nil {
			return err
		}
		identity, err := connect.Connect(cluster, args[0], args[1])
		if err != nil {
			return err
		}
		fmt.Printf("beam: %s\nidentity: %s\n", args[1], identity)
		return nil
	})
}
