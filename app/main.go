package main

import (
	"github.com/gin-gonic/gin"

	"go-container/app/api"
	"go-container/app/database"
	"go-container/app/docker"
	"go-container/app/utils"
)

func main() {
	database.Connect()
	docker.Connect()

	if err := utils.EnsureAdminUser(); err != nil {
		panic("failed to ensure admin user: " + err.Error())
	}

	router := gin.Default()

	api.RegisterRoutes(router)

	router.Run(":9000")
}
