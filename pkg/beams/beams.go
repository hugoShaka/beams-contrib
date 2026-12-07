// Package beams wraps "tsh beams".
package beams

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"

	"github.com/hugoshaka/beams-contrib/pkg/run"
)

// command puts --proxy before positional args, otherwise exec would forward it to the remote command.
func command(proxy, sub string, args ...string) *exec.Cmd {
	a := []string{"beams", sub}
	if proxy != "" {
		a = append(a, "--proxy="+proxy)
	}
	return exec.Command("tsh", append(a, args...)...)
}

type Beam struct {
	ID    string `json:"id"`
	UUID  string `json:"uuid"`
	Alias string `json:"alias"`
}

// Get accepts the beam ID or alias, as tsh does.
func Get(proxy, beam string) (Beam, error) {
	var beams []Beam
	if err := run.JSON(&beams, command(proxy, "ls", "--format=json")); err != nil {
		return Beam{}, err
	}
	for _, b := range beams {
		if b.ID == beam || b.Alias == beam {
			return b, nil
		}
	}
	return Beam{}, fmt.Errorf("beam %q not found", beam)
}

func Exec(proxy, beam, script string, stdin io.Reader) error {
	cmd := command(proxy, "exec", beam, script)
	cmd.Stdin = stdin
	return run.Run(cmd)
}

// CopyDir copies src into the beam's dst. scp cannot copy a directory's content,
// so src lands in /tmp first and is then moved, replacing entries with the same name.
func CopyDir(proxy, beam, src, dst string) error {
	if err := run.Run(command(proxy, "scp", "-r", src, beam+":/tmp")); err != nil {
		return err
	}
	tmp := "/tmp/" + filepath.Base(src)
	script := fmt.Sprintf(`mkdir -p %[2]s && cd %[1]s && for e in *; do rm -rf %[2]s/"$e" && mv "$e" %[2]s/; done && cd / && rmdir %[1]s`, tmp, dst)
	return Exec(proxy, beam, script, nil)
}
