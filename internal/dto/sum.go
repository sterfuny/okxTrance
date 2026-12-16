package dto

import (
	// "context"
	"fmt"
	"log"
	"time"
	"strconv"

	. "okxTrance/internal/constant"
	"okxTrance/internal/okxapi"

	"github.com/tigusigalpa/okx-go"
	"github.com/tigusigalpa/okx-go/models"
)

func rander(channel string,stream <-chan []byte) {
	for raw := range stream {
		message, err := models.DecodeWSMessage[models.Candle](raw)
		if err != nil {
			log.Printf("decode candle: %v", err)
			continue
		}
		for _, candel := range message.Data {
			ts, _ := strconv.ParseInt(candel.TS, 10, 64)
			// fmt.Println(time.Local)
			loc, _ := time.LoadLocation("Asia/Shanghai")
			t := time.UnixMilli(ts).In(loc)
			// now := t.Format("2000-01-01 00:00:00")
			fmt.Printf("%s start=%s now=%s\n", t.Format("15:04:05"), candel.O, candel.C)
			if candel.Confirm == "1" {
				fmt.Println("end")
			}
		}
	}
}

func CandleLive(instId string) {
	usedConns := okxapi.Smartused(Market)
	// a:=func(c *okxapi.WSConn) {
	// 	sid,err := c.NewSubchan(
	// 		Channel().Candle1m,
	// 		map[string]any{
	// 			"instId":instId,
	// 	})
	// 	if err != nil {
	// 		log.Fatalln(err)
	// 	}
	// }
	// a=a
	for _,c := range usedConns {
		fmt.Printf("c: %v\n", c)
		if c.WSPath == okxapi.FixURL(okx.WSBusinessURL) {
			sid,err := c.NewSubchan(
				Channel().Candle1m,
				map[string]any{
					"instId":instId,
			})
			if err != nil {
				log.Fatalln(err)
			}

			stream := c.GetStream(sid)

			for raw := range stream {
				message, err := models.DecodeWSMessage[models.Candle](raw)
				if err != nil {
					log.Printf("decode candle: %v", err)
					continue
				}
				for _, candel := range message.Data {
					ts, _ := strconv.ParseInt(candel.TS, 10, 64)
					// fmt.Println(time.Local)
					loc, _ := time.LoadLocation("Asia/Shanghai")
					t := time.UnixMilli(ts).In(loc)
					// now := t.Format("2000-01-01 00:00:00")
					fmt.Printf("%s start=%s now=%s\n", t.Format("15:04:05"), candel.O, candel.C)
					if candel.Confirm == "1" {
						fmt.Println("end")
					}
				}
			}
			// return rander[]()
		}
	}
}

func Candle(bar,after,before,limit string) {
	client,ctx := okxapi.GetRest()

	banance, err := client.Account.GetBalance(ctx, nil)
	if err != nil {
		log.Fatalln(err)
	}
	// out := banance
	for _, b := range banance {
		fmt.Println(b.TotalEq)
	}

	candle, err := client.Market.GetCandles(ctx, "ETH-USDT", &bar, &after, &before, &limit)
	if err != nil {
		log.Fatalln(err)
	}
	for _, c := range candle {
		fmt.Println(c)
	}
}
/*
func b() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ws := okx.NewWSClient("", "", "",
		// okx.WSPublicURL,
		env.ProxyWS+strings.TrimPrefix(okx.WSBusinessURL, "wss:/"),
		okx.WithWSSubscriptionBuffer(256))
	defer ws.Close()

	if err := ws.Connect(ctx); err != nil {
		log.Fatal(err)
	}

	stream, err := ws.Subscribe(
		ctx, "candle1m",
		map[string]any{
			"instId": "ETH-USDT",
		})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println()

	for raw := range stream {
		message, err := models.DecodeWSMessage[models.Candle](raw)
		if err != nil {
			log.Printf("decode candle: %v", err)
			continue
		}
		for _, candel := range message.Data {
			ts, _ := strconv.ParseInt(candel.TS, 10, 64)
			// fmt.Println(time.Local)
			loc, _ := time.LoadLocation("Asia/Shanghai")
			t := time.UnixMilli(ts).In(loc)
			// now := t.Format("2000-01-01 00:00:00")
			fmt.Printf("%s start=%s now=%s\n", t.Format("15:04:05"), candel.O, candel.C)
			if candel.Confirm == "1" {
				fmt.Println("end")
			}
		}
	}
}
*/
