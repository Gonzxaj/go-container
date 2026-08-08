package api

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.Engine) {
	router.Use(corsMiddleware())

	registerHealthRoutes(router)
	registerAuthRoutes(router)
	registerUserRoutes(router)
	registerDockerRoutes(router)
}
