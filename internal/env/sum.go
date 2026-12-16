package env

import(
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var(
	ApiKey, Secret, Passphrase string
	ProxyWS, BaseHTTP string
	Testing string
	ConnLimt int
)

func init() {
	if err := environment(); err != nil {
		log.Fatalf("env: %v",err)
	}
}
func environment() error {
	if err := godotenv.Load(".env"); err != nil {
		return err
	}

	ApiKey = os.Getenv("OKX_API_KEY")
	Secret = os.Getenv("OKX_SECRET_KEY")
	Passphrase = os.Getenv("OKX_PASSPHRASE")

	ProxyWS = os.Getenv("BASE_API_WS")
	BaseHTTP = os.Getenv("BASE_API_HTTP")

	Testing = os.Getenv("DEMO")	

	if connLimt,err := strconv.ParseInt(os.Getenv("API_connlimt"),10,64); err != nil {
		return fmt.Errorf("API_connlimt not available")
	}else{
		ConnLimt = int(connLimt)
	}
	return nil
}
