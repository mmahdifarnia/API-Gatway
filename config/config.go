package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	GRPC_AAA_SERVER_ADDR       string `envconfig:"GRPC_AAA_SERVER_ADDR" default:"localhost:50052"`
	GRPC_ARCHETYPE_SERVER_ADDR string `envconfig:"GRPC_ARCHETYPE_SERVER_ADDR" default:"localhost:50051"`
	GRPC_TLS                   bool   `envconfig:"GRPC_TLS" default:"false"`
	GQL_PLAYGROUND_ROUTE       string `envconfig:"GQL_PLAYGROUND_ROUTE" default:"/playground"`
	GQL_SERVER_ROUTE           string `envconfig:"GQL_SERVER_ROUTE" default:"/graphql"`
	APP_PORT                   string `envconfig:"APP_PORT" default:"3000"`
	APP_ENV                    string `envconfig:"APP_ENV" default:"development"`
	APP_NAME                   string `envconfig:"APP_NAME" default:"api-gateway_ms"`
	JWT_SECRET_KEY             string `envconfig:"JWT_SECRET_KEY" default:"secret"`
}

var APP_CONFIG Config

func InitializeEnviroment() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading api-gateway_ms .env file")
	}

	err = envconfig.Process("", &APP_CONFIG)
	if err != nil {
		log.Fatal("Error processing environment variables:", err)
	}
}
