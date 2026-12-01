package config

import (
	"os"
)

func envString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

const DefaultSecretKey = "default_secret_key"

var SECRET_KEY = envString("SECRET_KEY", DefaultSecretKey)

var (
	DB_HOST     = envString("DB_HOST", "localhost")
	DB_PORT     = envString("DB_PORT", "5432")
	DB_USER     = envString("DB_USER", "postgres")
	DB_PASSWORD = envString("DB_PASSWORD", "postgres")
	DB_NAME     = envString("DB_NAME", "go_container")
)

var DOCKER_SOCKET_PATH = envString("DOCKER_SOCKET_PATH", "/var/run/docker.sock")

// CRASH_LOG_PATH survives a hard process crash on disk (the DB write that
// would normally record it can't happen from inside a dying process); its
// contents get replayed into the Log table on the next clean startup.
var CRASH_LOG_PATH = envString("CRASH_LOG_PATH", "logs/crash.log")

// STACKS_DIR holds the docker-compose.yml/.env scratch files `docker compose`
// runs against. The Stack row in the DB is the source of truth — these files
// are rewritten from it before every operation.
var STACKS_DIR = envString("STACKS_DIR", "stacks")

var CORS_ALLOWED_ORIGIN = envString("CORS_ALLOWED_ORIGIN", "http://localhost:5173")
