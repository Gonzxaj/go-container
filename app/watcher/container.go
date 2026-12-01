// Package watcher forces a container's logs into the database the moment it
// dies, since Docker only keeps stdout/stderr on disk until the container is
// removed (or its log driver rotates them away).
package watcher

import (
	"context"
	"log"
	"time"

	"gorm.io/gorm"

	"go-container/clients"
	"go-container/models"
)

const (
	deathLogTail   = "500"
	reconnectDelay = 2 * time.Second
)

// WatchContainerDeaths listens for Docker "die" events forever, saving each
// dead container's recent logs to the Log table. It reconnects on stream
// errors (daemon restart, socket hiccup) instead of giving up.
func WatchContainerDeaths(ctx context.Context, db *gorm.DB) {
	for {
		err := clients.WatchContainerDeaths(ctx, func(evt clients.ContainerDeathEvent) {
			saveDeathLog(ctx, db, evt)
		})

		if ctx.Err() != nil {
			return
		}

		log.Printf("watcher: docker events stream ended, reconnecting: %v", err)
		time.Sleep(reconnectDelay)
	}
}

func saveDeathLog(ctx context.Context, db *gorm.DB, evt clients.ContainerDeathEvent) {
	body, _, err := clients.FetchContainerLogs(ctx, evt.ContainerID, deathLogTail, false)
	if err != nil {
		log.Printf("watcher: failed to fetch logs for dead container %s: %v", evt.ContainerID, err)
		body = []byte("(failed to fetch container logs: " + err.Error() + ")")
	}

	exitCode := evt.ExitCode
	entry := models.Log{
		Source:        models.LogSourceContainer,
		ContainerID:   evt.ContainerID,
		ContainerName: evt.ContainerName,
		ExitCode:      &exitCode,
		Message:       string(body),
	}
	if err := models.CreateLog(db, &entry); err != nil {
		log.Printf("watcher: failed to save log for dead container %s: %v", evt.ContainerID, err)
	}
}
