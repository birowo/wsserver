package main

import (
	"crypto/sha1"
	"encoding/base64"
)

const (
	upgrade_ = " 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: "
	ugLen_  = len(upgrade_)
	rnrn    = "\r\n\r\n"
	rnrnLen = len(rnrn)
	sWsA    = "0123456789112345678921234567" + rnrn
	upgrade = upgrade_ + sWsA
	ugLen   = len(upgrade)
	SWsKLen = 24
)

type SWsK [SWsKLen]byte

func Upgrade(secWebsocketKey SWsK) (buf [ugLen]byte) {
	buf = [ugLen]byte([]byte(upgrade))
	key := []byte("012345678911234567892123258EAFA5-E914-47DA-95CA-C5AB0DC85B11")
	copy(key, secWebsocketKey[:])
	hash := sha1.Sum(key)
	base64.StdEncoding.Encode(
		buf[ugLen_:], hash[:],
	)
	return
}
func main() {
	sWsK := []byte("dGhlIHNhbXBsZSBub25jZQ==")
	if len(sWsK) != SWsKLen {
		return
	}
	hdr := Upgrade(SWsK(sWsK))
	println(string(hdr[:]))
	println(string(hdr[ugLen_:ugLen-rnrnLen]) == "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=")
}
