package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-container/app/auth"
	"go-container/app/database"
	"go-container/app/models"
	"go-container/app/utils"
)

func registerUserRoutes(router *gin.Engine) {
	users := router.Group("/users", auth.RequireAuth)
	users.GET("", listUsersHandler)
	users.POST("", auth.RequireRole(models.RoleAdministrator), createUserHandler)
	users.PATCH("/:id/deactivate", auth.RequireRole(models.RoleAdministrator), deactivateUserHandler)
	users.PATCH("/:id", updateUserHandler)
	users.DELETE("/:id", deleteUserHandler)
}

func listUsersHandler(c *gin.Context) {
	users, err := models.ListUsers(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list users"})
		return
	}

	items := make([]json.RawMessage, len(users))
	for i, u := range users {
		raw, err := json.Marshal(u)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to encode users"})
			return
		}
		items[i] = raw
	}

	utils.Paginate(c, items)
}

func createUserHandler(c *gin.Context) {
	var req utils.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !req.Role.Valid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role"})
		return
	}

	user, err := models.CreateUser(database.DB, req.Username, req.Email, req.Password, req.Role)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "username or email already in use"})
		return
	}

	c.JSON(http.StatusCreated, user)
}

// updateUserHandler lets a user edit their own account, or an administrator edit any account.
// Only an administrator can change the role field.
func updateUserHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	isSelf := auth.CurrentUserID(c) == uint(id)
	isAdmin := auth.CurrentRole(c) == models.RoleAdministrator
	if !isSelf && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		return
	}

	var req utils.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Role != "" {
		if !isAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": "only an administrator can change roles"})
			return
		}
		if !req.Role.Valid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid role"})
			return
		}
	}

	user, err := models.FindUserByID(database.DB, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Password != "" {
		if err := user.SetPassword(req.Password); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}
	}
	if req.Role != "" {
		user.Role = req.Role
	}

	if err := user.Update(database.DB); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "username or email already in use"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// deleteUserHandler deactivates the caller's own account, or hard-deletes any
// account when called by an administrator on someone else's account.
func deleteUserHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	isSelf := auth.CurrentUserID(c) == uint(id)
	isAdmin := auth.CurrentRole(c) == models.RoleAdministrator
	if !isSelf && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		return
	}

	user, err := models.FindUserByID(database.DB, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if isSelf {
		err = user.Deactivate(database.DB)
	} else {
		err = user.Delete(database.DB)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove user"})
		return
	}

	c.Status(http.StatusNoContent)
}

func deactivateUserHandler(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	user, err := models.FindUserByID(database.DB, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if err := user.Deactivate(database.DB); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to deactivate user"})
		return
	}

	c.Status(http.StatusNoContent)
}
