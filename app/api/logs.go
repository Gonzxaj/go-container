package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-container/auth"
	"go-container/database"
	"go-container/models"
	"go-container/utils"
)

func registerLogRoutes(router *gin.Engine) {
	router.GET("/logs", auth.RequireAuth, auth.RequireRole(models.RoleAdministrator), listLogsHandler)
}

// listLogsHandler returns saved container-death and system-crash logs, most
// recent first, optionally filtered by ?source=container|system.
func listLogsHandler(c *gin.Context) {
	source := models.LogSource(c.Query("source"))
	if source != "" && source != models.LogSourceContainer && source != models.LogSourceSystem {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid source"})
		return
	}

	logs, err := models.ListLogs(database.DB, source)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list logs"})
		return
	}

	items := make([]json.RawMessage, len(logs))
	for i, l := range logs {
		raw, err := json.Marshal(l)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode logs"})
			return
		}
		items[i] = raw
	}

	utils.Paginate(c, items)
}
