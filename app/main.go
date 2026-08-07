package main

import (
	"github.com/gin-gonic/gin"

	"go-container/app/api"
	"go-container/app/database"
)

func main() {
	database.Connect()

	router := gin.Default()

	api.RegisterRoutes(router)

	router.Run(":9000")
}
