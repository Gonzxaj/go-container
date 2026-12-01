package clients

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"

	"go-container/config"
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

// DockerContainerIsTty reports whether a container was created with Tty
// enabled, which determines whether its logs stream is raw or multiplexed.
func DockerContainerIsTty(ctx context.Context, containerID string) (bool, error) {
	resp, err := DockerDo(ctx, http.MethodGet, "/containers/"+containerID+"/json", nil)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	var info struct {
		Config struct {
			Tty bool `json:"Tty"`
		} `json:"Config"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return false, err
	}
	return info.Config.Tty, nil
}

// DemuxLogs strips Docker's stdout/stderr multiplexing frames (used when a
// container's Tty is disabled) and returns the concatenated log text.
func DemuxLogs(r io.Reader) ([]byte, error) {
	var out bytes.Buffer
	header := make([]byte, 8)
	for {
		if _, err := io.ReadFull(r, header); err != nil {
			if err == io.EOF {
				return out.Bytes(), nil
			}
			return nil, err
		}
		size := binary.BigEndian.Uint32(header[4:8])
		if _, err := io.CopyN(&out, r, int64(size)); err != nil {
			return nil, err
		}
	}
}

// FetchContainerLogs returns a container's last `tail` log lines as plain
// text, demultiplexing Docker's stdout/stderr framing when needed, along with
// Docker's response status so callers can pass through errors (e.g. 404 for
// an unknown container). Shared by the /docker/containers/:id/logs endpoint
// and the crash watcher.
func FetchContainerLogs(ctx context.Context, containerID, tail string, timestamps bool) ([]byte, int, error) {
	tty, err := DockerContainerIsTty(ctx, containerID)
	if err != nil {
		return nil, 0, err
	}

	path := "/containers/" + containerID + "/logs?follow=false&stdout=true&stderr=true&tail=" + tail +
		"&timestamps=" + strconv.FormatBool(timestamps)
	resp, err := DockerDo(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	if resp.StatusCode != http.StatusOK {
		return body, resp.StatusCode, nil
	}

	if tty {
		return body, resp.StatusCode, nil
	}
	demuxed, err := DemuxLogs(bytes.NewReader(body))
	return demuxed, resp.StatusCode, err
}

// ContainerDeathEvent describes a container that just exited, as reported by
// the Docker "die" event.
type ContainerDeathEvent struct {
	ContainerID   string
	ContainerName string
	ExitCode      int
}

// WatchContainerDeaths streams Docker's event feed filtered to container
// "die" events and invokes onDeath for each one. It blocks until the stream
// ends (daemon restart, network blip, or ctx cancellation) and returns the
// resulting error so the caller can decide whether to reconnect.
func WatchContainerDeaths(ctx context.Context, onDeath func(ContainerDeathEvent)) error {
	filters := `{"type":["container"],"event":["die"]}`
	path := "/events?filters=" + url.QueryEscape(filters)

	resp, err := DockerDo(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	decoder := json.NewDecoder(resp.Body)
	for {
		var evt struct {
			ID    string `json:"id"`
			Actor struct {
				Attributes map[string]string `json:"Attributes"`
			} `json:"Actor"`
		}
		if err := decoder.Decode(&evt); err != nil {
			return err
		}

		exitCode := 0
		if code, ok := evt.Actor.Attributes["exitCode"]; ok {
			fmt.Sscanf(code, "%d", &exitCode)
		}

		callDeathHandler(onDeath, ContainerDeathEvent{
			ContainerID:   evt.ID,
			ContainerName: strings.TrimPrefix(evt.Actor.Attributes["name"], "/"),
			ExitCode:      exitCode,
		})
	}
}

// callDeathHandler runs onDeath with a recover guard so a bug in a single
// handler invocation can't take down the whole events stream.
func callDeathHandler(onDeath func(ContainerDeathEvent), evt ContainerDeathEvent) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("docker: recovered panic handling death event for %s: %v", evt.ContainerID, r)
		}
	}()
	onDeath(evt)
}
