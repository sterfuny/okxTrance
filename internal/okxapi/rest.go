package okxapi

import (
	"context"
	"net/http"

	"github.com/tigusigalpa/okx-go"
	// "github.com/tigusigalpa/okx-go/models"

	"okxTrance/internal/env"
)

var (
	// bar, after, before, lim = "1m", "", "", "100" // candle
	// ccy = []string{"USDT", "USDC", "USDG"}
	client *okx.RestClient
	ctx context.Context
)

type headerRT struct {
	base    http.RoundTripper
	headers map[string]string
}

func (t *headerRT) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context()) // 不修改原请求
	for k, v := range t.headers {
		req.Header.Set(k, v)
	}
	return t.base.RoundTrip(req)
}

func init() {
	reinit()
}
func Restart() {
	reinit()
}

func reinit() {
	opts := []okx.Option{okx.WithBaseURL(env.BaseHTTP)}
	if env.Testing == "true" {
		opts = append(opts, okx.WithDemoTrading())
	}

	ctx = context.Background()
	client = okx.NewRestClient(
		env.ApiKey, env.Secret, env.Passphrase,
		opts...
	)
}

func GetRest() (*okx.RestClient, context.Context){
	return client,ctx
}
