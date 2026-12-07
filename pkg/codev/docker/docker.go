// Package docker implements codev.Runtime on a docker daemon.
package docker

import (
	"archive/tar"
	"bytes"
	"context"
	_ "embed"
	"os"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"

	"github.com/hugoshaka/beams-contrib/pkg/codev"
)

const (
	name       = "docker"
	label      = "codev"
	entrypoint = "/codev-entrypoint.sh"
)

//go:embed entrypoint.sh
var entrypointScript []byte

type Runtime struct {
	c *client.Client
}

var _ codev.Runtime = (*Runtime)(nil)

func New() (*Runtime, error) {
	c, err := client.New(client.FromEnv)
	if err != nil {
		return nil, err
	}
	return &Runtime{c: c}, nil
}

func (r *Runtime) Name() string { return name }

func (r *Runtime) New(ctx context.Context, authServer, codevName, token, image string) (codev.Instance, error) {
	pwd, err := os.Getwd()
	if err != nil {
		return codev.Instance{}, err
	}

	// The container name is the codev name so docker enforces uniqueness.
	_, err = r.c.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: codevName,
		Config: &container.Config{
			Image:      image,
			Labels:     map[string]string{label: codevName},
			Entrypoint: []string{entrypoint},
			Cmd:        []string{"teleport", "start", "--auth-server", authServer, "--nodename", codevName, "--roles=node", "--token=" + token, "--permit-user-env", "--labels=" + label + "=" + codevName},
		},
		HostConfig: &container.HostConfig{
			Mounts: []mount.Mount{
				{
					Type:   mount.TypeBind,
					Source: pwd,
					Target: "/workspace",
				},
			},
		},
	})
	if err != nil {
		return codev.Instance{}, err
	}
	// Copied rather than bind-mounted so the codev does not depend on files on the docker host.
	if err := r.copyEntrypoint(ctx, codevName); err != nil {
		return codev.Instance{}, err
	}
	return r.Start(ctx, codev.Instance{Name: codevName})
}

func (r *Runtime) List(ctx context.Context) ([]codev.Instance, error) {
	res, err := r.c.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: make(client.Filters).Add("label", label),
	})
	if err != nil {
		return nil, err
	}
	out := make([]codev.Instance, 0, len(res.Items))
	for _, s := range res.Items {
		out = append(out, codev.Instance{
			Name:    s.Labels[label],
			Running: s.State == container.StateRunning,
			Runtime: name,
			Created: time.Unix(s.Created, 0),
		})
	}
	return out, nil
}

func (r *Runtime) Start(ctx context.Context, i codev.Instance) (codev.Instance, error) {
	if _, err := r.c.ContainerStart(ctx, i.Name, client.ContainerStartOptions{}); err != nil {
		return codev.Instance{}, err
	}
	return r.inspect(ctx, i.Name)
}

func (r *Runtime) Stop(ctx context.Context, i codev.Instance) (codev.Instance, error) {
	if _, err := r.c.ContainerStop(ctx, i.Name, client.ContainerStopOptions{}); err != nil {
		return codev.Instance{}, err
	}
	return r.inspect(ctx, i.Name)
}

func (r *Runtime) Remove(ctx context.Context, i codev.Instance) error {
	// RemoveVolumes drops anonymous volumes, which would otherwise leak with every codev.
	_, err := r.c.ContainerRemove(ctx, i.Name, client.ContainerRemoveOptions{Force: true, RemoveVolumes: true})
	return err
}

func (r *Runtime) inspect(ctx context.Context, codevName string) (codev.Instance, error) {
	res, err := r.c.ContainerInspect(ctx, codevName, client.ContainerInspectOptions{})
	if err != nil {
		return codev.Instance{}, err
	}
	c := res.Container
	created, _ := time.Parse(time.RFC3339Nano, c.Created)
	return codev.Instance{
		Name:    strings.TrimPrefix(c.Name, "/"),
		Running: c.State != nil && c.State.Running,
		Runtime: name,
		Created: created,
	}, nil
}

func (r *Runtime) copyEntrypoint(ctx context.Context, codevName string) error {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	if err := tw.WriteHeader(&tar.Header{Name: strings.TrimPrefix(entrypoint, "/"), Mode: 0o755, Size: int64(len(entrypointScript))}); err != nil {
		return err
	}
	if _, err := tw.Write(entrypointScript); err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	_, err := r.c.CopyToContainer(ctx, codevName, client.CopyToContainerOptions{DestinationPath: "/", Content: &buf})
	return err
}
