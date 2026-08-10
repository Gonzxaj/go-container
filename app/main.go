package main

import (
	"github.com/gin-gonic/gin"

	"go-container/api"
	"go-container/database"
	"go-container/clients"
	"go-container/utils"
)

func main() {
	database.Connect()
	clients.DockerConnect()

	if err := utils.EnsureAdminUser(); err != nil {
		panic("failed to ensure admin user: " + err.Error())
	}

	router := gin.Default()

	api.RegisterRoutes(router)

	router.Run(":9000")
}
