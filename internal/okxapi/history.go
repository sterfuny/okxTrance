package okxapi

import (
	"context"
	"fmt"
	"log"
	// "net/http"

	"github.com/tigusigalpa/okx-go"
	// "github.com/tigusigalpa/okx-go/models"

	"okxTrance/internal/env"
)

var (
	bar, after, before, lim = "1m", "", "", "100" // candle
	ccy = []string{"USDT", "USDC", "USDG"}
)

// type headerRT struct {
// 	base    http.RoundTripper
// 	headers map[string]string
// }
//
// func (t *headerRT) RoundTrip(req *http.Request) (*http.Response, error) {
// 	req = req.Clone(req.Context()) // 不修改原请求
// 	for k, v := range t.headers {
// 		req.Header.Set(k, v)
// 	}
// 	return t.base.RoundTrip(req)
// }

func Candle() {
	client := okx.NewRestClient(
		env.ApiKey, env.Secret, env.Passphrase,
		// "cpgo.linelinkd.dpdns.org"
		// okx.WithDemoTrading(),
		okx.WithBaseURL(env.BaseHTTP),
		// okx.WithHTTPClient(
		// 	&http.Client{
		// 		Transport: &headerRT{
		// 			base: http.DefaultTransport,
		// 			headers: map[string]string{
		// 				"proxy_browser": "sterfuny",
		// 			},
		// 		},
		// 	},
		// ),
	)
	ctx := context.Background()

	banance, err := client.Account.GetBalance(ctx, nil)
	if err != nil {
		log.Fatalln(err)
	}
	// out := banance
	for _, b := range banance {
		fmt.Println(b.TotalEq)
	}

	candle, err := client.Market.GetCandles(ctx, "ETH-USDT", &bar, &after, &before, &lim)
	if err != nil {
		log.Fatalln(err)
	}
	for _, c := range candle {
		fmt.Println(c)
	}

}
