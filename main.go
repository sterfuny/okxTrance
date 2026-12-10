package main

import (
	// "context"
	// "fmt"
	// "log"
	// "strconv"
	// "strings"
	// "time"

	// "github.com/tigusigalpa/okx-go"
	// "github.com/tigusigalpa/okx-go/models"
	//
	// "okxTrance/internal/env"
	// "okxTrance/internal/okxapi"
)

// var WSclients []okx.WSClient

func main() {
}

// func addWS(client *okx.Client, channel string, args map[string]interface{}) {
// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()
//
// 	ws := okx.NewWSClient(
// 		env.ApiKey, env.Secret, env.Passphrase,
// 		okx.WithWSSubscriptionBuffer(256))
// 	defer ws.Close()
//
// 	if err := ws.Connect(ctx); err != nil {
// 		log.Fatal(err)
// 	}
//
// 	stream, err := ws.Subscribe(
// 		ctx, "tickers",
// 		map[string]interface{}{
// 			"instId": "BTC-USDT",
// 		})
// 	if err != nil {
// 		log.Fatal(err)
// 	}
//
// 	for raw := range stream {
// 		message, err := models.DecodeWSMessage[models.Ticker](raw)
// 		if err != nil {
// 			log.Printf("decode ticker: %v", err)
// 			continue
// 		}
// 		for _, ticker := range message.Data {
// 			fmt.Printf("%s last=%s\n", ticker.InstID, ticker.Last)
// 		}
// 	}
// 	client := okx.NewWSClient()
// }
//
// func a() {
// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()
//
// 	ws := okx.NewWSClient("", "", "",
// 		// okx.WSPublicURL,
// 		env.ProxyWS+strings.TrimPrefix(okx.WSPublicURL, "wss:/"),
// 		okx.WithWSSubscriptionBuffer(256))
// 	defer ws.Close()
//
// 	if err := ws.Connect(ctx); err != nil {
// 		log.Fatal(err)
// 	}
//
// 	stream, err := ws.Subscribe(
// 		ctx, "tickers",
// 		map[string]interface{}{
// 			"instId": "BTC-USDT",
// 		})
// 	if err != nil {
// 		log.Fatal(err)
// 	}
//
// 	for raw := range stream {
// 		message, err := models.DecodeWSMessage[models.Ticker](raw)
// 		if err != nil {
// 			log.Printf("decode ticker: %v", err)
// 			continue
// 		}
// 		for _, ticker := range message.Data {
// 			fmt.Printf("%s last=%s\n", ticker.InstID, ticker.Last)
// 		}
// 	}
// }
//
// func b() {
// 	ctx, cancel := context.WithCancel(context.Background())
// 	defer cancel()
//
// 	ws := okx.NewWSClient("", "", "",
// 		// okx.WSPublicURL,
// 		env.ProxyWS+strings.TrimPrefix(okx.WSBusinessURL, "wss:/"),
// 		okx.WithWSSubscriptionBuffer(256))
// 	defer ws.Close()
//
// 	if err := ws.Connect(ctx); err != nil {
// 		log.Fatal(err)
// 	}
//
// 	stream, err := ws.Subscribe(
// 		ctx, "candle1m",
// 		map[string]interface{}{
// 			"instId": "ETH-USDT",
// 		})
// 	if err != nil {
// 		log.Fatal(err)
// 	}
//
// 	for raw := range stream {
// 		message, err := models.DecodeWSMessage[models.Candle](raw)
// 		if err != nil {
// 			log.Printf("decode candle: %v", err)
// 			continue
// 		}
// 		for _, candel := range message.Data {
// 			ts, _ := strconv.ParseInt(candel.TS, 10, 64)
// 			// fmt.Println(time.Local)
// 			loc, _ := time.LoadLocation("Asia/Shanghai")
// 			t := time.UnixMilli(ts).In(loc)
// 			// now := t.Format("2000-01-01 00:00:00")
// 			fmt.Printf("%s start=%s now=%s\n", t.Format("15:04:05"), candel.O, candel.C)
// 			if candel.Confirm == "1" {
// 				fmt.Println("end")
// 			}
// 		}
// 	}
// }
