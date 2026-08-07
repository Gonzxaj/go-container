package utils

import (
	"fmt"

	"go-container/app/auth"
	"go-container/app/database"
	"go-container/app/models"
)

const (
	adminUsernameLength = 8
	adminPasswordLength = 16
)

// EnsureAdminUser creates a random administrator account if none exists yet,
// printing the generated credentials to the console.
func EnsureAdminUser() error {
	var count int64
	if err := database.DB.Model(&models.User{}).Where("role = ?", models.RoleAdministrator).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	username, err := RandomString(adminUsernameLength)
	if err != nil {
		return err
	}
	password, err := RandomString(adminPasswordLength)
	if err != nil {
		return err
	}

	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	admin := models.User{
		Username: username,
		Email:    username + "@admin.local",
		Password: hashedPassword,
		Role:     models.RoleAdministrator,
		IsActive: true,
	}

	if err := database.DB.Create(&admin).Error; err != nil {
		return err
	}

	fmt.Println("no administrator user found — created one:")
	fmt.Printf("  username: %s\n", username)
	fmt.Printf("  password: %s\n", password)

	return nil
}
