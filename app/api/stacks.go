package api

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-container/auth"
	"go-container/database"
	"go-container/models"
	"go-container/stacks"
	"go-container/utils"
)

func registerStackRoutes(router *gin.Engine) {
	group := router.Group("/stacks", auth.RequireAuth, auth.RequireRole(models.RoleAdministrator))

	group.GET("", listStacksHandler)
	group.GET("/:name", getStackHandler)
	group.POST("", createStackHandler)
	group.PUT("/:name", updateStackHandler)
	group.POST("/:name/start", startStackHandler)
	group.POST("/:name/stop", stopStackHandler)
	group.POST("/:name/pull", pullStackHandler)
	group.POST("/:name/force-deploy", forceDeployStackHandler)
	group.DELETE("/:name", deleteStackHandler)
}

type stackContentRequest struct {
	Compose string `json:"compose" binding:"required"`
	EnvVars string `json:"env_vars"`
}

func listStacksHandler(c *gin.Context) {
	list, err := models.ListStacks(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list stacks"})
		return
	}

	items := make([]json.RawMessage, len(list))
	for i, s := range list {
		raw, err := json.Marshal(s)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode stacks"})
			return
		}
		items[i] = raw
	}

	utils.Paginate(c, items)
}

func getStackHandler(c *gin.Context) {
	stack, err := models.FindStackByName(database.DB, c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stack not found"})
		return
	}
	c.JSON(http.StatusOK, stack)
}

// createStackHandler creates a stack and deploys it immediately (`docker
// compose up -d`), same as Portainer's "Deploy the stack" button.
func createStackHandler(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
		stackContentRequest
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !stacks.ValidName(req.Name) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid name: use lowercase letters, digits, - and _, starting with a letter or digit"})
		return
	}

	stack := models.Stack{Name: req.Name, Compose: req.Compose, EnvVars: req.EnvVars, Status: models.StackStatusStopped}
	if err := models.CreateStack(database.DB, &stack); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "a stack with that name already exists"})
		return
	}

	if err := stacks.Deploy(c.Request.Context(), database.DB, &stack); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "deploy failed", "output": stack.LastError})
		return
	}

	c.JSON(http.StatusCreated, stack)
}

// updateStackHandler replaces a stack's compose/env content and redeploys it
// (`docker compose up -d`), applying whatever changed (new/removed services,
// image tags, env vars) in place.
func updateStackHandler(c *gin.Context) {
	stack, err := models.FindStackByName(database.DB, c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stack not found"})
		return
	}

	var req stackContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	stack.Compose = req.Compose
	stack.EnvVars = req.EnvVars

	if err := stacks.Deploy(c.Request.Context(), database.DB, &stack); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "deploy failed", "output": stack.LastError})
		return
	}

	c.JSON(http.StatusOK, stack)
}

// startStackHandler redeploys a stack from its currently saved content —
// useful to bring it back up after a stop, or to retry after an error.
func startStackHandler(c *gin.Context) {
	stack, err := models.FindStackByName(database.DB, c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stack not found"})
		return
	}
	if err := stacks.Deploy(c.Request.Context(), database.DB, &stack); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "start failed", "output": stack.LastError})
		return
	}
	c.JSON(http.StatusOK, stack)
}

// pullStackHandler fetches the latest images for the stack's services
// (`docker compose pull`) and redeploys with them.
func pullStackHandler(c *gin.Context) {
	stack, err := models.FindStackByName(database.DB, c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stack not found"})
		return
	}
	if err := stacks.Pull(c.Request.Context(), database.DB, &stack); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "pull failed", "output": stack.LastError})
		return
	}
	c.JSON(http.StatusOK, stack)
}

// forceDeployStackHandler tears the stack down along with its images,
// rebuilds everything with no build cache, and brings it back up.
func forceDeployStackHandler(c *gin.Context) {
	stack, err := models.FindStackByName(database.DB, c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stack not found"})
		return
	}
	if err := stacks.ForceDeploy(c.Request.Context(), database.DB, &stack); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "force deploy failed", "output": stack.LastError})
		return
	}
	c.JSON(http.StatusOK, stack)
}

func stopStackHandler(c *gin.Context) {
	stack, err := models.FindStackByName(database.DB, c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stack not found"})
		return
	}
	if err := stacks.Stop(c.Request.Context(), database.DB, &stack); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "stop failed", "output": stack.LastError})
		return
	}
	c.JSON(http.StatusOK, stack)
}

// deleteStackHandler tears the stack down (`docker compose down`, optionally
// `-v` via ?remove_volumes=true) and removes its record.
func deleteStackHandler(c *gin.Context) {
	stack, err := models.FindStackByName(database.DB, c.Param("name"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stack not found"})
		return
	}
	removeVolumes := c.Query("remove_volumes") == "true"
	if err := stacks.Remove(c.Request.Context(), database.DB, &stack, removeVolumes); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to remove stack", "output": stack.LastError})
		return
	}
	c.Status(http.StatusNoContent)
}
