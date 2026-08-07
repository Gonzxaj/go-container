package clients

import (
	"context"
	"io"
	"net"
	"net/http"

	"go-container/app/config"
)

var httpClient *http.Client

func DockerConnect() {
	httpClient = &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", config.DOCKER_SOCKET_PATH)
			},
		},
	}
}

func DockerDo(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, "http://docker"+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return httpClient.Do(req)
}
