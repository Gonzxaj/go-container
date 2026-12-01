package api

import (
	"github.com/gin-gonic/gin"

	"go-container/static"
)

func RegisterRoutes(router *gin.Engine) {
	router.Use(corsMiddleware())

	registerHealthRoutes(router)
	registerAuthRoutes(router)
	registerUserRoutes(router)
	registerDockerRoutes(router)
	registerLogRoutes(router)
	registerStackRoutes(router)

	static.Register(router)
}
