package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	GRPC_AAA_SERVER_ADDR       string `envconfig:"GRPC_AAA_SERVER_ADDR" default:"localhost:50051"`
	GRPC_ARCHETYPE_SERVER_ADDR string `envconfig:"GRPC_ARCHETYPE_SERVER_ADDR" default:"localhost:50052"`
	GRPC_TLS                   bool   `envconfig:"GRPC_TLS" default:"false"`
	GRPC_SERVER_CERT_FILE      string `envconfig:"GRPC_SERVER_CERT_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/server_cert.pem"`
	GRPC_SERVER_KEY_FILE       string `envconfig:"GRPC_SERVER_KEY_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/server_key.pem"`
	GRPC_CA_FILE               string `envconfig:"GRPC_CA_FILE" default:"/home/mahdi/Projects/Mirror-Map/Backend/certs/ca_cert.pem"`
	GQL_PLAYGROUND_ROUTE       string `envconfig:"GQL_PLAYGROUND_ROUTE" default:"/playground"`
	GQL_SERVER_ROUTE           string `envconfig:"GQL_SERVER_ROUTE" default:"/graphql"`
	APP_PORT                   string `envconfig:"APP_PORT" default:"3000"`
	APP_ENV                    string `envconfig:"APP_ENV" default:"development"`
	APP_NAME                   string `envconfig:"APP_NAME" default:"api-gateway_ms"`
	JWT_SECRET_KEY             string `envconfig:"JWT_SECRET_KEY" default:"secret"`
}

var APP_CONFIG Config

func InitializeEnviroment() {
	// Try to load .env file, but don't fail if it doesn't exist
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, using default configuration")
	}

	err = envconfig.Process("", &APP_CONFIG)
	if err != nil {
		log.Fatal("Error processing environment variables:", err)
	}
}
