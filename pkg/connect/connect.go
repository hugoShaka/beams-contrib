package connect

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/hugoshaka/beams-contrib/pkg/beams"
	"github.com/hugoshaka/beams-contrib/pkg/run"
)

const manifests = `kind: bot
version: v1
metadata:
  name: %[1]s
spec:
  roles: [editor, access]
  traits:
    - name: logins
      values: [root]
    - name: kubernetes_groups
      values: ["system:master"]
---
kind: token
version: v2
metadata:
  name: %[2]s
spec:
  roles: [Bot]
  join_method: bound_keypair
  bot_name: %[1]s
  bound_keypair:
    onboarding:
      registration_secret: %[3]s
      must_register_before: %[4]s
`

const tbotConfig = `version: v2
proxy_server: %s
onboarding:
  join_method: bound_keypair
  token: %s
  bound_keypair:
    registration_secret: %s
storage:
  type: directory
  path: %[4]s/storage
services:
  - type: identity
    destination:
      type: directory
      path: %[4]s/user
`

// Connect runs outside of a beam.
// It assumes the user is logged in to 2 clusters:
// - beams cluster
// - a target cluster the user wants to let the beam access
//
// The command creates a bot and a token in the target cluster,
// then runs a long-lived tbot service in the beam to maintain an identity for the target cluster.
// It returns the identity file path in the beam, relative to the beam user's home.
func Connect(beamsCluster, targetCluster string, beamName string) (string, error) {
	log.Printf("Preflight: connect to beams cluster %q", beamsCluster)
	if _, err := proxyAddr(beamsCluster); err != nil {
		return "", err
	}
	log.Printf("Preflight: connect to target cluster %q", targetCluster)
	proxy, err := proxyAddr(targetCluster)
	if err != nil {
		return "", err
	}
	log.Printf("Preflight: find beam %q", beamName)
	if _, err := beams.Get(beamsCluster, beamName); err != nil {
		return "", err
	}

	// Not "beam-" prefixed: that namespace belongs to the beams system bots.
	botName := "bc-connect-" + beamName
	// A fresh token per run avoids reusing a token already bound to a previous keypair.
	token, secret := rand.Text(), rand.Text()
	log.Printf("Creating bot %q and token", botName)
	create := exec.Command("tctl", "--auth-server="+targetCluster, "create", "-f")
	create.Stdin = strings.NewReader(fmt.Sprintf(manifests, botName, token, secret, time.Now().Add(time.Hour).Format(time.RFC3339)))
	if err := run.Run(create); err != nil {
		return "", err
	}

	dir := "remote/" + targetCluster
	service := "tbot-" + targetCluster
	// The state is wiped because the previous keypair is bound to an old token.
	// beamctl services can't be deleted, so an existing one is restarted: it reads the new config.
	// The beam's own Teleport env would point tbot at the beams cluster instead of the target.
	script := fmt.Sprintf(`rm -rf %[1]s && mkdir -p %[1]s && cat > %[1]s/tbot.yaml && `+
		`{ beamctl restart %[2]s || beamctl start --name %[2]s -- env -u TELEPORT_LOGIN_AGENT_DIR -u TELEPORT_PROXY -u TELEPORT_TOOLS_VERSION -u TELEPORT_CLUSTER -u TELEPORT_AUTH_SERVER tbot start -c %[1]s/tbot.yaml; } && `+
		`timeout 60 sh -c 'until [ -f %[1]s/user/identity ]; do sleep 1; done'`, dir, service)
	log.Printf("Crafting script %q", script)
	// The config is streamed over stdin so no temp file is needed on either side.
	config := strings.NewReader(fmt.Sprintf(tbotConfig, proxy, token, secret, dir))
	log.Printf("Starting tbot service %q in beam", service)
	if err := beams.Exec(beamsCluster, beamName, script, config); err != nil {
		return "", err
	}
	return dir + "/user/identity", nil
}

// proxyAddr also serves as the login check: tsh status fails without a valid profile.
func proxyAddr(cluster string) (string, error) {
	var status struct {
		Active struct {
			ProfileURL string `json:"profile_url"`
		} `json:"active"`
	}
	if err := run.JSON(&status, exec.Command("tsh", "status", "--proxy="+cluster, "--format=json")); err != nil {
		return "", err
	}
	u, err := url.Parse(status.Active.ProfileURL)
	if err != nil {
		return "", err
	}
	return u.Host, nil
}
