package constants

import(
	"time"
)

const (
	writeWait = 1 * time.Second
	holdWait  = 30 * time.Second //Im not server
	pingSpit  = (holdWait * 9) / 10
)

const (
	ws = iota
	wss
	http
	https
)
