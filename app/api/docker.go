package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"go-container/auth"
	"go-container/clients"
	"go-container/models"
	"go-container/utils"
	"go-container/ws"
)

func registerDockerRoutes(router *gin.Engine) {
	group := router.Group("/docker", auth.RequireAuth, auth.RequireRole(models.RoleAdministrator))

	group.GET("/containers", dockerListHandler(http.MethodGet, "/containers/json?all=true", ""))
	group.GET("/containers/:id", dockerProxyParam(http.MethodGet, "/containers/%s/json"))
	group.GET("/containers/:id/stats", dockerProxyParam(http.MethodGet, "/containers/%s/stats?stream=false"))
	group.GET("/containers/:id/shell", ws.DockerShellHandler)
	group.GET("/containers/:id/logs", dockerLogsHandler)
	group.GET("/containers/:id/logs/live", ws.DockerLogsHandler)
	group.POST("/containers", dockerProxy(http.MethodPost, "/containers/create"))
	group.POST("/containers/:id/start", dockerProxyParam(http.MethodPost, "/containers/%s/start"))
	group.POST("/containers/:id/stop", dockerProxyParam(http.MethodPost, "/containers/%s/stop"))
	group.POST("/containers/:id/restart", dockerProxyParam(http.MethodPost, "/containers/%s/restart"))
	group.POST("/containers/:id/update", dockerProxyParam(http.MethodPost, "/containers/%s/update"))
	group.DELETE("/containers/:id", dockerProxyParam(http.MethodDelete, "/containers/%s"))

	group.GET("/images", dockerListHandler(http.MethodGet, "/images/json", ""))
	group.GET("/images/:id", dockerProxyParam(http.MethodGet, "/images/%s/json"))
	group.DELETE("/images/:id", dockerProxyParam(http.MethodDelete, "/images/%s"))

	group.GET("/networks", dockerListHandler(http.MethodGet, "/networks", ""))
	group.GET("/networks/:id", dockerProxyParam(http.MethodGet, "/networks/%s"))
	group.POST("/networks", dockerProxy(http.MethodPost, "/networks/create"))
	group.DELETE("/networks/:id", dockerProxyParam(http.MethodDelete, "/networks/%s"))

	group.GET("/volumes", dockerListHandler(http.MethodGet, "/volumes", "Volumes"))
	group.GET("/volumes/:id", dockerProxyParam(http.MethodGet, "/volumes/%s"))
	group.POST("/volumes", dockerProxy(http.MethodPost, "/volumes/create"))
	group.DELETE("/volumes/:id", dockerProxyParam(http.MethodDelete, "/volumes/%s"))

	group.POST("/exec/:execId/resize", ws.DockerExecResizeHandler)
}

// dockerProxy forwards the request as-is to the given Docker API path.
func dockerProxy(method, path string) gin.HandlerFunc {
	return func(c *gin.Context) {
		proxyToDocker(c, method, withQuery(path, c))
	}
}

// dockerProxyParam forwards the request to a Docker API path built from the ":id" route param.
func dockerProxyParam(method, pathTemplate string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := strings.Replace(pathTemplate, "%s", c.Param("id"), 1)
		proxyToDocker(c, method, withQuery(path, c))
	}
}

// dockerListHandler fetches the full list from Docker and paginates it with
// page/page_size query params, since Docker's API has no native pagination.
// unwrapKey is the JSON object key holding the array (e.g. "Volumes"), or ""
// if the response body is itself a bare array.
func dockerListHandler(method, path, unwrapKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := clients.DockerDo(c.Request.Context(), method, withQuery(path, c), nil)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach docker daemon"})
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "failed to read docker response"})
			return
		}
		if resp.StatusCode != http.StatusOK {
			c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
			return
		}

		var items []json.RawMessage
		if unwrapKey == "" {
			err = json.Unmarshal(body, &items)
		} else {
			var wrapper map[string]json.RawMessage
			if err = json.Unmarshal(body, &wrapper); err == nil {
				err = json.Unmarshal(wrapper[unwrapKey], &items)
			}
		}
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "unexpected docker response"})
			return
		}

		utils.Paginate(c, items)
	}
}

// dockerLogsHandler returns a container's last N log lines — the standard way
// to see what a crashed container wrote before it died, since Docker keeps
// stdout/stderr on disk even after the container stops.
func dockerLogsHandler(c *gin.Context) {
	containerID := c.Param("id")

	tty, err := clients.DockerContainerIsTty(c.Request.Context(), containerID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach docker daemon"})
		return
	}

	tail := c.DefaultQuery("tail", "100")
	timestamps := c.DefaultQuery("timestamps", "false")
	path := "/containers/" + containerID + "/logs?follow=false&stdout=true&stderr=true&tail=" + tail + "&timestamps=" + timestamps

	resp, err := clients.DockerDo(c.Request.Context(), http.MethodGet, path, nil)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach docker daemon"})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to read docker response"})
		return
	}
	if resp.StatusCode != http.StatusOK {
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
		return
	}

	if !tty {
		if body, err = clients.DemuxLogs(bytes.NewReader(body)); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "failed to parse docker logs"})
			return
		}
	}

	c.Data(http.StatusOK, "text/plain; charset=utf-8", body)
}

func withQuery(path string, c *gin.Context) string {
	query := c.Request.URL.RawQuery
	if query == "" {
		return path
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + query
}

func proxyToDocker(c *gin.Context, method, path string) {
	resp, err := clients.DockerDo(c.Request.Context(), method, path, c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to reach docker daemon"})
		return
	}
	defer resp.Body.Close()

	c.DataFromReader(resp.StatusCode, resp.ContentLength, resp.Header.Get("Content-Type"), resp.Body, nil)
}
