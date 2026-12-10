package okxapi

import (
	"context"
	"strings"

	"github.com/tigusigalpa/okx-go"

	"okxTrance/internal/env"
)

type WSConn struct{
	ws *okx.WSClient
	streams *[]<-chan []byte
	note int
	drop func()
	ctx context.Context
}

func summonWS(apiKey, secret, passphrase string, wsURL string, note int) (*WSConn, error) {
	ctx, cancel := context.WithCancel(context.Background())

	if env.ProxyWS != "" {
		wsURL = env.ProxyWS+strings.TrimPrefix(wsURL, "wss:/")
	}
	ws := okx.NewWSClient(
		apiKey,secret,passphrase,
		wsURL,
		okx.WithWSSubscriptionBuffer(256),
	)

	if err := ws.Connect(ctx); err != nil {
		return nil,err
	}

	kill := func() {
		defer cancel()
		defer ws.Close()
	}

	return &WSConn{ws,nil,note,kill,ctx}, nil
}

func (c *WSConn) NewSubchan(channel string,args map[string]interface{}) error {
	ws := c.ws
	ctx := c.ctx 
	stream, err := ws.Subscribe(ctx,channel,args)
	if err != nil {
		return err
	}
	if c.streams == nil {
		c.streams = &[]<-chan []byte{stream}
	} else {
		*c.streams = append(*c.streams, stream)
	}
	return nil
}

func (c *WSConn) DisSubchan(channel string) error {
	ws := c.ws
	ctx := c.ctx 
	stream, err := ws.Unsubscribe()Subscribe(ctx,channel,args)
	if err != nil {
		return err
	}
	if c.streams == nil {
		c.streams = &[]<-chan []byte{stream}
	} else {
		*c.streams = append(*c.streams, stream)
	}
	return nil
}
