package okxapi

import (
	"log"
	"fmt"
	"time"
	"strings"
	"strconv"

	"okxTrance/internal/constant"
	"okxTrance/internal/env"

	"github.com/tigusigalpa/okx-go"
	"github.com/tigusigalpa/okx-go/models"
)

var WSConnList []*WSConn

func FixURL(URL string) string {
	if env.ProxyWS != "" {
		URL = env.ProxyWS+strings.TrimPrefix(URL, "wss:/")
	}
	return URL
}

func Smartused(pathType int) []*WSConn {
	var tmp []*WSConn

	switch(pathType){
	case constant.CCY:
		tmp = append(tmp, touchWS(okx.WSPublicURL))
		break
	case constant.Market:
		tmp = append(tmp, touchWS(okx.WSPublicURL))
		tmp = append(tmp, touchWS(okx.WSBusinessURL))
		break
	case constant.Trade:
		tmp = append(tmp, touchWS(okx.WSPrivateURL))
		break
	default:
		log.Fatalln("wtf unknown wsURL type?")
	}
	return tmp
}

func touchWS(wsURL string) *WSConn {
	fixwsURL := wsURL
	if env.ProxyWS != "" {
		fixwsURL = env.ProxyWS+strings.TrimPrefix(wsURL, "wss:/")
	}
	for _, WSConn := range WSConnList {
		if WSConn.WSPath == fixwsURL {
			log.Println("find available conn")
			return WSConn
		}
	}

	if len(WSConnList) >= env.ConnLimt && env.ConnLimt != 0{
		log.Println("conn more then limt,cant create new")
		return nil
	}
	c,err := summonWS(env.ApiKey,env.Secret,env.Passphrase,fixwsURL)
	if err != nil {
		log.Println(err)
		return touchWS(fixwsURL)
	}
	log.Println("create new conn")
	WSConnList = append(WSConnList, c)
	return touchWS(wsURL)
}

func chanToData(ch *<-chan []byte) {
	stream := *ch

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
