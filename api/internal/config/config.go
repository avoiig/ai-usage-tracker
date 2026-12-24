// Package config lê a configuração da API das variáveis de ambiente.
package config

import "os"

type Config struct {
	Port             string
	DynamoDBEndpoint string
	TableName        string
	DeveloperIndex   string
}

// Load usa valores padrão que funcionam fora do Docker (`go run ./cmd/api`).
// No docker-compose, todos são definidos explicitamente.
func Load() Config {
	return Config{
		Port:             getenv("PORT", "8080"),
		DynamoDBEndpoint: getenv("DYNAMODB_ENDPOINT", "http://localhost:4566"),
		TableName:        getenv("DYNAMODB_TABLE", "usage-events"),
		DeveloperIndex:   getenv("DYNAMODB_DEVELOPER_INDEX", "developer-timestamp-index"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
