package okxapi

import (
	"context"
	"fmt"

	"github.com/tigusigalpa/okx-go"
)

type channelArgs struct {
	channel string
	args map[string]interface{}
}

type WSConn struct{
	ws *okx.WSClient
	streams []*<-chan []byte
	streamsArgs []channelArgs
	WSPath string // proxyURL
	drop func()
	ctx context.Context
}

func summonWS(apiKey, secret, passphrase string, wsURL string) (*WSConn, error) {
	ctx, cancel := context.WithCancel(context.Background())
	fmt.Printf("wsURL: %v\n", wsURL)
	// vanillaPath := wsURL

	// if env.ProxyWS != "" {
	// 	wsURL = env.ProxyWS+strings.TrimPrefix(wsURL, "wss:/")
	// }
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

	return &WSConn{ws,nil,nil,wsURL,kill,ctx}, nil
}

func (c *WSConn) NewSubchan(channel string,args map[string]interface{}) (int,error) {
	ws := c.ws
	ctx := c.ctx 
	stream, err := ws.Subscribe(ctx,channel,args)
	if err != nil {
		return -1,err
	}

	l1,l2 := len(c.streams),len(c.streamsArgs)
	if l1 != l2 {
		return -1,fmt.Errorf("stream slice int is not same")
	}
	c.streams = append(c.streams, &stream)
	c.streamsArgs = append(c.streamsArgs, channelArgs{channel,args})
	return l1,nil
}

func (c *WSConn) DisSubchan(id int) error {
	if !exists(c.streams, id) {
		return fmt.Errorf("cannot DisSubchan: No such streams[%d]",id)
	}
	ws := c.ws
	ch,args := c.streamsArgs[id].channel,c.streamsArgs[id].args

	if err := ws.Unsubscribe(ch,args); err != nil {
		return err
	}
	return nil
}

func (c *WSConn) GetStream(id int) <-chan []byte {
	if exists(c.streams, id) {
		return *c.streams[id]
	}
	return nil
}

func exists[T any](l []T,i int) bool {
	return i>=0 && i <len(l)
}
