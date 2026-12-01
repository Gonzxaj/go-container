package main

import (
	"context"
	"io"
	"log"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/gin-gonic/gin"

	"go-container/api"
	"go-container/clients"
	"go-container/database"
	"go-container/logging"
	"go-container/utils"
	"go-container/watcher"
)

func main() {
	database.Connect()
	logging.RecoverPreviousCrash(database.DB)

	crashFile, err := logging.OpenCrashLog()
	if err != nil {
		panic("failed to open crash log: " + err.Error())
	}
	defer crashFile.Close()

	out := io.MultiWriter(os.Stdout, crashFile)
	log.SetOutput(out)
	gin.DefaultWriter = out
	gin.DefaultErrorWriter = out

	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC: %v\n%s", r, debug.Stack())
			os.Exit(1)
		}
	}()

	clients.DockerConnect()

	if err := utils.EnsureAdminUser(); err != nil {
		panic("failed to ensure admin user: " + err.Error())
	}

	watchCtx, cancelWatch := context.WithCancel(context.Background())
	defer cancelWatch()
	go watcher.WatchContainerDeaths(watchCtx, database.DB)

	router := gin.Default()
	api.RegisterRoutes(router)

	go func() {
		if err := router.Run(":9000"); err != nil {
			log.Printf("FATAL: server stopped unexpectedly: %v", err)
			os.Exit(1)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	cancelWatch()
	logging.ClearCrashLog()
}
