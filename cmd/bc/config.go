package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/hugoshaka/beams-contrib/pkg/config"
)

const configUsage = `usage:
  bc config show  Print the config as JSON.
  bc config edit  Edit the config in $EDITOR.`

func init() {
	register("config", "show or edit the bc config", func(cfg config.Config, args []string) error {
		if len(args) != 1 {
			return errors.New(configUsage)
		}
		switch args[0] {
		case "show":
			return configShow(cfg)
		case "edit":
			return configEdit(cfg)
		}
		return errors.New(configUsage)
	})
}

func configShow(c config.Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// configEdit edits a temp copy so a bad edit never corrupts the real config.
func configEdit(c config.Config) error {
	// No omitempty on Config, so every settable field shows up.
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp("", "bc-config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	// Via sh so EDITOR may carry args, e.g. "code --wait".
	cmd := exec.Command("sh", "-c", editor+` "$1"`, "sh", f.Name())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	b, err = os.ReadFile(f.Name())
	if err != nil {
		return err
	}
	// Reject unknown fields to catch typos.
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var edited config.Config
	if err := d.Decode(&edited); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	return config.SaveConfig(edited)
}
