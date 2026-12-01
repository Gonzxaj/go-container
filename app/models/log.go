package models

import (
	"time"

	"gorm.io/gorm"
)

type LogSource string

const (
	LogSourceContainer LogSource = "container"
	LogSourceSystem    LogSource = "system"
)

// Log persists container crash output and go-container's own crash traces,
// since Docker eventually rotates/discards a dead container's logs and a
// crashed process can't be queried for anything after the fact.
type Log struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Source        LogSource `gorm:"not null" json:"source"`
	ContainerID   string    `json:"container_id,omitempty"`
	ContainerName string    `json:"container_name,omitempty"`
	ExitCode      *int      `json:"exit_code,omitempty"`
	Message       string    `gorm:"type:text;not null" json:"message"`
	CreatedAt     time.Time `json:"created_at"`
}

func CreateLog(db *gorm.DB, l *Log) error {
	return db.Create(l).Error
}

func ListLogs(db *gorm.DB, source LogSource) ([]Log, error) {
	var logs []Log
	query := db.Order("created_at DESC")
	if source != "" {
		query = query.Where("source = ?", source)
	}
	err := query.Find(&logs).Error
	return logs, err
}
