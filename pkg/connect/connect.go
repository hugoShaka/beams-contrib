package connect

import (
	"fmt"
	"log"
	"net/url"
	"os/exec"
	"strings"

	"github.com/hugoshaka/beams-contrib/pkg/beams"
	"github.com/hugoshaka/beams-contrib/pkg/run"
)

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
// then runs a oneshot tbot in the beam to obtain an identity for the target cluster.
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
	// tctl picks the tsh profile matching --auth-server.
	tctl := []string{"--auth-server=" + targetCluster, "bots"}
	log.Printf("Check if bot %q already exists", botName)
	var bots []struct {
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
	}
	if err := run.JSON(&bots, exec.Command("tctl", append(tctl, "ls", "--format=json")...)); err != nil {
		return "", err
	}
	for _, b := range bots {
		if b.Metadata.Name != botName {
			continue
		}
		log.Print("Bot already exists, removing it")
		// Recreating is simpler than rotating the token of an existing bot.
		if err := run.Run(exec.Command("tctl", append(tctl, "rm", botName)...)); err != nil {
			return "", err
		}
	}
	const role = "editor"
	log.Printf("Creating bot %q with role %q", botName, role)
	var bot struct {
		TokenID            string `json:"token_id"`
		RegistrationSecret string `json:"registration_secret"`
	}
	if err := run.JSON(&bot, exec.Command("tctl", append(tctl, "add", botName, "--roles="+role, "--ttl=12h", "--format=json")...)); err != nil {
		return "", err
	}

	// The config is streamed over stdin so no temp file is needed on either side.
	dir := "remote/" + targetCluster
	// The beam's own Teleport env would point tbot at the beams cluster instead of the target.
	script := fmt.Sprintf("unset TELEPORT_LOGIN_AGENT_DIR TELEPORT_PROXY TELEPORT_TOOLS_VERSION TELEPORT_CLUSTER TELEPORT_AUTH_SERVER && mkdir -p %[1]s && cat > %[1]s/tbot.yaml && tbot start -c %[1]s/tbot.yaml --oneshot", dir)
	log.Printf("Crafting script %q", script)
	config := strings.NewReader(fmt.Sprintf(tbotConfig, proxy, bot.TokenID, bot.RegistrationSecret, dir))
	log.Print("Obtaining identity in beam")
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
