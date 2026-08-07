package ws

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"go-container/app/clients"
)

var shellUpgrader = websocket.Upgrader{
	// Auth is enforced by the JWT, not by Origin — this is an internal admin
	// API and the frontend may be served from a different origin.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// DockerShellHandler opens an interactive shell inside a container: creates a
// Docker exec session, attaches to its raw tty stream, and bridges it to a
// WebSocket so a browser terminal (e.g. xterm.js) can drive it.
func DockerShellHandler(c *gin.Context) {
	containerID := c.Param("id")
	cmd := c.DefaultQuery("cmd", "/bin/sh")

	createBody, _ := json.Marshal(gin.H{
		"AttachStdin":  true,
		"AttachStdout": true,
		"AttachStderr": true,
		"Tty":          true,
		"Cmd":          []string{cmd},
	})

	resp, err := clients.DockerDo(c.Request.Context(), http.MethodPost, "/containers/"+containerID+"/exec", bytes.NewReader(createBody))
	if err != nil {
		log.Printf("shell[%s]: docker daemon unreachable: %v", containerID, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach docker daemon"})
		return
	}
	defer resp.Body.Close()

	var created struct {
		Id string `json:"Id"`
	}
	decodeErr := json.NewDecoder(resp.Body).Decode(&created)
	if resp.StatusCode != http.StatusCreated || decodeErr != nil || created.Id == "" {
		log.Printf("shell[%s]: exec create failed: status=%d decodeErr=%v", containerID, resp.StatusCode, decodeErr)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to create exec session"})
		return
	}

	execConn, execReader, err := clients.DockerExecAttach(c.Request.Context(), created.Id)
	if err != nil {
		log.Printf("shell[%s]: exec attach failed: %v", containerID, err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to attach to exec session"})
		return
	}
	defer execConn.Close()

	ws, err := shellUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("shell[%s]: websocket upgrade failed: %v", containerID, err)
		return
	}
	defer ws.Close()

	// Browsers can't read WebSocket handshake response headers, so the exec ID
	// (needed for the resize endpoint) is sent as the first message instead.
	if err := ws.WriteJSON(gin.H{"type": "ready", "exec_id": created.Id}); err != nil {
		return
	}

	done := make(chan struct{}, 2)

	go func() {
		defer func() { done <- struct{}{} }()
		for {
			_, data, err := ws.ReadMessage()
			if err != nil {
				return
			}
			if _, err := execConn.Write(data); err != nil {
				log.Printf("shell[%s]: stdin write error: %v", created.Id, err)
				return
			}
		}
	}()

	go func() {
		defer func() { done <- struct{}{} }()
		buf := make([]byte, 4096)
		for {
			n, err := execReader.Read(buf)
			if n > 0 {
				if writeErr := ws.WriteMessage(websocket.BinaryMessage, buf[:n]); writeErr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	<-done
}

// DockerExecResizeHandler resizes the tty of an active exec session via h/w query params.
func DockerExecResizeHandler(c *gin.Context) {
	path := "/exec/" + c.Param("execId") + "/resize"
	if q := c.Request.URL.RawQuery; q != "" {
		path += "?" + q
	}

	resp, err := clients.DockerDo(c.Request.Context(), http.MethodPost, path, nil)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach docker daemon"})
		return
	}
	defer resp.Body.Close()

	c.Status(resp.StatusCode)
}
