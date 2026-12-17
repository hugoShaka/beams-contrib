package codev

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"os/exec"
	"time"
)

func Bootstrap(ctx context.Context, runtime Runtime, authServer, name, image string) (Instance, error) {
	// tsh is checked upfront too so we do not leave a codev behind that we cannot wait for.
	for _, bin := range []string{"tctl", "tsh"} {
		if _, err := exec.LookPath(bin); err != nil {
			return Instance{}, err
		}
	}

	log.Printf("Creating join token for %s\n", name)
	token := rand.Text()
	if out, err := exec.CommandContext(ctx, "tctl", "--auth-server="+authServer, "tokens", "add", "--type=node", "--ttl=10m", "--value="+token).CombinedOutput(); err != nil {
		return Instance{}, fmt.Errorf("creating token: %w: %s", err, out)
	}

	log.Printf("Starting codev instance %s\n", name)
	instance, err := runtime.New(ctx, authServer, name, token, image)
	if err != nil {
		return Instance{}, err
	}

	log.Println("Waiting for the codev to show up in teleport.")
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	for {
		found, err := nodeExists(ctx, authServer, name)
		if ctx.Err() != nil {
			return instance, fmt.Errorf("waiting for codev %q to join: %w", name, ctx.Err())
		}
		if err != nil {
			return instance, err
		}
		if found {
			log.Printf("Codev %s is now reachable in teleport.\n", name)
			return instance, nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
}

func nodeExists(ctx context.Context, authServer, name string) (bool, error) {
	out, err := exec.CommandContext(ctx, "tsh", "--proxy="+authServer, "ls", "--format=json").Output()
	if err != nil {
		return false, fmt.Errorf("listing nodes: %w", err)
	}
	var nodes []struct {
		Spec struct {
			Hostname string `json:"hostname"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(out, &nodes); err != nil {
		return false, err
	}
	for _, n := range nodes {
		if n.Spec.Hostname == name {
			return true, nil
		}
	}
	return false, nil
}
