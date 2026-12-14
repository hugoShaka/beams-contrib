package docker

import (
	"archive/tar"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/moby/moby/client"
	"github.com/moby/moby/client/pkg/jsonmessage"
)

//go:embed install-curl.sh
var installCurlScript []byte

func (r *Runtime) Build(ctx context.Context, authServer, source, target string) error {
	script, err := fetch(ctx, "https://"+authServer+"/scripts/install.sh")
	if err != nil {
		return err
	}
	dockerfile := fmt.Appendf(nil, `FROM %s
COPY install-curl.sh install.sh /tmp/
RUN sh /tmp/install-curl.sh && sh /tmp/install.sh && rm /tmp/install-curl.sh /tmp/install.sh
`, source)

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, f := range []struct {
		name string
		body []byte
	}{{"Dockerfile", dockerfile}, {"install-curl.sh", installCurlScript}, {"install.sh", script}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o644, Size: int64(len(f.body))}); err != nil {
			return err
		}
		if _, err := tw.Write(f.body); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}

	res, err := r.c.ImageBuild(ctx, &buf, client.ImageBuildOptions{Tags: []string{target}, Remove: true})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	// Build errors arrive in the stream, not as the call error.
	return jsonmessage.DisplayStream(res.Body, os.Stdout)
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: %s", url, res.Status)
	}
	return io.ReadAll(res.Body)
}
