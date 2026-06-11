package config

import "os"

// GetDBHost retrieves the database host from the environment, defaulting to localhost
func GetDBHost() string {
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		return "localhost"
	}
	return dbHost
}