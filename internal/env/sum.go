package env

import (
	// "fmt"
	"log"
	"os"
	// "path/filepath"

	"github.com/joho/godotenv"
)

var (
	ApiKey, Secret, Passphrase string
	ProxyWS, BaseHTTP          string
	Testing                    string
)

func init() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("cant load .env: %v", err)
	}

	ApiKey = os.Getenv("OKX_API_KEY")
	Secret = os.Getenv("OKX_SECRET_KEY")
	Passphrase = os.Getenv("OKX_PASSPHRASE")

	ProxyWS = os.Getenv("BASE_API_WS")
	BaseHTTP = os.Getenv("BASE_API_HTTP")

	Testing = os.Getenv("DEMO")
}
