package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerHealthRoutes(router *gin.Engine) {
	router.GET("/health", healthHandler)
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
