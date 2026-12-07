package push_code

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"strconv"

	"github.com/hugoshaka/beams-contrib/pkg/beams"
	"github.com/hugoshaka/beams-contrib/pkg/run"
)

// ShallowPush pushes the commits in baseRef..targetRef to the "working" branch of ~/code in the beam.
// It returns the repository path in the beam.
func ShallowPush(baseRef, targetRef, beam, beamCluster string) (string, error) {
	root, err := run.Output(exec.Command("git", "rev-parse", "--show-toplevel"))
	if err != nil {
		return "", err
	}
	log.Printf("Found git repo %q", root)

	b, err := beams.Get(beamCluster, beam)
	if err != nil {
		return "", err
	}
	log.Printf("Found beam %q (%s)", b.ID, b.UUID)

	// Resolved upfront so the clone fetches exactly what was counted, even if refs move meanwhile.
	target, err := run.Output(exec.Command("git", "rev-parse", "--verify", targetRef+"^{commit}"))
	if err != nil {
		return "", err
	}
	count, err := run.Output(exec.Command("git", "rev-list", "--count", baseRef+".."+target))
	if err != nil {
		return "", err
	}
	if count == "0" {
		return "", fmt.Errorf("no commits in %s..%s", baseRef, targetRef)
	}
	log.Printf("Keeping %s commits from %s..%s", count, baseRef, targetRef)

	tmp, err := os.MkdirTemp("", "bc-push-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	log.Printf("Created temp dir %q", tmp)

	// file:// because git ignores --depth for local paths.
	if err := run.Run(exec.Command("git", "init", "-q", tmp)); err != nil {
		return "", err
	}
	n, err := strconv.Atoi(count)
	if err != nil {
		return "", err
	}
	// +1 so the shallow boundary is the base commit, not the first pushed one, keeping its diff intact.
	if err := run.Run(exec.Command("git", "-C", tmp, "fetch", "-q", "--depth="+strconv.Itoa(n+1), "file://"+root, target)); err != nil {
		return "", err
	}
	log.Printf("Shallow cloned %s", target)

	// shallowUpdate is required for the beam to accept a push from a shallow clone.
	const dir = "code"
	if err := beams.Exec(beamCluster, beam, "mkdir -p ~/"+dir+" && cd ~/"+dir+" && git init -q --initial-branch=empty && git config receive.shallowUpdate true", nil); err != nil {
		return "", err
	}
	log.Printf("Initialized ~/%s in beam", dir)

	host := beamCluster
	if h, _, err := net.SplitHostPort(beamCluster); err == nil {
		host = h
	}
	remote := "beams-" + b.ID
	url := fmt.Sprintf("ssh://beams@%s.%s/home/beams/%s/.git", b.UUID, host, dir)
	if err := run.Run(exec.Command("git", "-C", tmp, "remote", "add", remote, url)); err != nil {
		return "", err
	}
	log.Printf("Added remote %q (%s)", remote, url)

	if err := run.Run(exec.Command("git", "-C", tmp, "push", "-q", remote, target+":refs/heads/working")); err != nil {
		return "", err
	}
	log.Print("Pushed to the working branch")

	if err := beams.Exec(beamCluster, beam, "cd ~/"+dir+" && git checkout -q working", nil); err != nil {
		return "", err
	}
	log.Print("Checked out the working branch in beam")
	return "/home/beams/" + dir, nil
}
