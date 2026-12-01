package models

import (
	"time"

	"gorm.io/gorm"
)

type StackStatus string

const (
	StackStatusRunning StackStatus = "running"
	StackStatusStopped StackStatus = "stopped"
	StackStatusError   StackStatus = "error"
)

// Stack is a docker-compose project managed through the `docker compose` CLI.
// Compose and EnvVars are the source of truth for what's deployed — they get
// rewritten to disk before every operation, since the app container's own
// filesystem isn't guaranteed to survive a restart.
type Stack struct {
	ID         uint        `gorm:"primaryKey" json:"id"`
	Name       string      `gorm:"unique;not null" json:"name"`
	Compose    string      `gorm:"type:text;not null" json:"compose"`
	EnvVars    string      `gorm:"type:text" json:"env_vars"`
	Status     StackStatus `gorm:"not null;default:stopped" json:"status"`
	LastOutput string      `gorm:"type:text" json:"last_output,omitempty"`
	LastError  string      `gorm:"type:text" json:"last_error,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

func CreateStack(db *gorm.DB, s *Stack) error {
	return db.Create(s).Error
}

func FindStackByName(db *gorm.DB, name string) (Stack, error) {
	var s Stack
	err := db.Where("name = ?", name).First(&s).Error
	return s, err
}

func ListStacks(db *gorm.DB) ([]Stack, error) {
	var stacks []Stack
	err := db.Order("name").Find(&stacks).Error
	return stacks, err
}

func DeleteStackByName(db *gorm.DB, name string) error {
	return db.Where("name = ?", name).Delete(&Stack{}).Error
}
