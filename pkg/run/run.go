// Package run executes CLI tools such as tsh and tctl.
package run

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Run includes the command output in errors because tsh and tctl explain failures there.
func Run(cmd *exec.Cmd) error {
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w: %s", strings.Join(cmd.Args, " "), err, out)
	}
	return nil
}

// Output returns stdout without the trailing newline, keeping stderr apart so it cannot corrupt the result.
func Output(cmd *exec.Cmd) (string, error) {
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", strings.Join(cmd.Args, " "), err, stderr.String())
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

// JSON runs cmd and decodes its stdout into v.
func JSON(v any, cmd *exec.Cmd) error {
	out, err := Output(cmd)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(out), v)
}
