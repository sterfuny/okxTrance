package okxapi

import(
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/tigusigalpa/okx-go"
	"github.com/tigusigalpa/okx-go/models"

	"okxTrance/internal/env"
	"okxTrance/internal/constent"
)

var WSConnList []*WSConn = []*WSConn{}

func Smartused(URLPathT int) {
	// num := len(WSConnList)
	// if num >= 5 {
	// 	log.Println("cant add,to many ws")
	// }

	switch(URLPathT){
	case constent.CCY:
	case constent.Earnings:
	case constent.Market:
	case constent.Trade:
		touchWS(URLPathT)
	default:
		log.Fatalln("wtf unknown wsURL type?")
	}
}

func touchWS(t int) *WSConn {
	
	// time.Sleep(1*time.Second)
	for _, WSConn := range WSConnList {
		if WSConn.note == t {
			return WSConn
		}
	}

	c,err := summonWS(env.ApiKey,env.Secret,env.Passphrase,env.ProxyWS, t)
	if err != nil {
		log.Println(err)
		return touchWS(t)
	}
	WSConnList = append(WSConnList, c)
	return touchWS(t)
}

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
// 		map[string]any{
// 			"instId": "ETH-USDT",
// 		})
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	fmt.Println()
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
}
