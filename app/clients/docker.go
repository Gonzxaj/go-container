package clients

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"strings"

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

// DockerExecAttach starts an exec session and returns the raw hijacked connection
// for its tty stream (bidirectional: write = stdin, read = combined stdout/stderr).
//
// httputil.ClientConn is deprecated, but it's the only stdlib way to reclaim the
// raw connection after Docker upgrades it to a raw stream on exec/start — the
// official Docker Go SDK uses the same approach internally.
func DockerExecAttach(ctx context.Context, execID string) (net.Conn, *bufio.Reader, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", config.DOCKER_SOCKET_PATH)
	if err != nil {
		return nil, nil, err
	}

	clientConn := httputil.NewClientConn(conn, nil)

	req, err := http.NewRequest(http.MethodPost, "http://docker/exec/"+execID+"/start", strings.NewReader(`{"Detach":false,"Tty":true}`))
	if err != nil {
		conn.Close()
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	if _, err := clientConn.Do(req); err != nil && err != httputil.ErrPersistEOF {
		conn.Close()
		return nil, nil, err
	}

	hijacked, reader := clientConn.Hijack()
	return hijacked, reader, nil
}
