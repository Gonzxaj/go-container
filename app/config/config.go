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

var CORS_ALLOWED_ORIGIN = envString("CORS_ALLOWED_ORIGIN", "http://localhost:5173")
