// Package logging persists go-container's own crash output. A process that
// panics or gets killed can't write to Postgres about its own death, so the
// standard logger is teed into a local file (config.CRASH_LOG_PATH) that
// survives the crash; the next clean startup reads it back and files it into
// the Log table.
package logging

import (
	"log"
	"os"
	"path/filepath"

	"gorm.io/gorm"

	"go-container/config"
	"go-container/models"
)

// OpenCrashLog opens (creating if needed) the crash log file for appending.
// The caller should tee its logger output into the returned file.
func OpenCrashLog() (*os.File, error) {
	if dir := filepath.Dir(config.CRASH_LOG_PATH); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return os.OpenFile(config.CRASH_LOG_PATH, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}

// ClearCrashLog truncates the crash log. Call it after a clean shutdown, or
// once RecoverPreviousCrash has copied its contents into the database.
func ClearCrashLog() {
	if err := os.Truncate(config.CRASH_LOG_PATH, 0); err != nil && !os.IsNotExist(err) {
		log.Printf("crashlog: failed to clear crash log: %v", err)
	}
}

// RecoverPreviousCrash reads whatever a previous run left behind in the crash
// log — a clean shutdown always clears it, so leftover content means the
// process died without going through that path — saves it to the Log table,
// and clears the file so it isn't replayed again. Call before OpenCrashLog
// starts appending the current run's output to the same file.
func RecoverPreviousCrash(db *gorm.DB) {
	content, err := os.ReadFile(config.CRASH_LOG_PATH)
	if err != nil || len(content) == 0 {
		return
	}

	entry := models.Log{Source: models.LogSourceSystem, Message: string(content)}
	if err := models.CreateLog(db, &entry); err != nil {
		log.Printf("crashlog: found a previous crash but failed to save it to db, keeping file for next boot: %v", err)
		return
	}

	ClearCrashLog()
}
