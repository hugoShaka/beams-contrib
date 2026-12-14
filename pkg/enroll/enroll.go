// Package enroll joins hosts to the beams cluster as SSH nodes.
package enroll

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/hugoshaka/beams-contrib/pkg/config"
	"github.com/hugoshaka/beams-contrib/pkg/run"
)

const shebang = "#!/bin/sh\n"

const script = shebang + `set -eu
curl -fsSL %[1]s | bash
teleport configure --output=file --roles=node --proxy=%[2]s --token=%[3]s --node-labels=beams-contrib=true
systemctl enable teleport
systemctl start teleport
`

// EnrollNode creates a short-lived node token and returns a sh script that joins a host with it.
// The script must run as root.
func EnrollNode(cfg config.Config) (string, error) {
	cluster := cfg.DefaultBeamCluster
	if cluster == "" {
		return "", errors.New("default-beam-cluster is not set")
	}
	var tok struct {
		Token string `json:"token"`
	}
	cmd := exec.Command("tctl", "--auth-server="+cluster, "tokens", "add", "--type=node", "--ttl=20m", "--format=json")
	if err := run.JSON(&tok, cmd); err != nil {
		return "", err
	}
	if tok.Token == "" {
		return "", errors.New("tctl returned an empty token")
	}
	url := "https://" + cluster + "/scripts/install.sh"
	return fmt.Sprintf(script, quote(url), quote(cluster), quote(tok.Token)), nil
}

// quote single-quotes s for sh, since the cluster comes from user config.
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

const awsHelp = `Pass the file as user-data when starting the instance:
  aws ec2 run-instances --user-data file://PATH_TO_LOCAL_FILE ...
The token expires in 20 minutes.
See https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/user-data.html`

// EnrollNodeAWS returns cloud-init user-data and usage instructions.
// cloud-init runs runcmd once, on first boot.
func EnrollNodeAWS(cfg config.Config) (string, string, error) {
	s, err := EnrollNode(cfg)
	if err != nil {
		return "", "", err
	}
	// A block literal needs no YAML escaping, only indentation.
	body := strings.TrimSuffix(strings.TrimPrefix(s, shebang), "\n")
	body = "    " + strings.ReplaceAll(body, "\n", "\n    ")
	return "#cloud-config\nruncmd:\n  - |\n" + body + "\n", awsHelp, nil
}

const gcpHelp = `Pass the file as a startup script when creating the instance:
  gcloud compute instances create --metadata-from-file=startup-script=PATH_TO_LOCAL_SCRIPT ...
The token expires in 20 minutes.
See https://docs.cloud.google.com/compute/docs/instances/startup-scripts/linux`

// gcpGuard skips enrollment on reboot: GCE runs startup-script on every boot, and the token is single-use.
const gcpGuard = "[ -f /etc/teleport.yaml ] && exit 0\n"

// EnrollNodeGCP returns a GCE startup script and usage instructions.
func EnrollNodeGCP(cfg config.Config) (string, string, error) {
	s, err := EnrollNode(cfg)
	if err != nil {
		return "", "", err
	}
	return shebang + gcpGuard + strings.TrimPrefix(s, shebang), gcpHelp, nil
}
