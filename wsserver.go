package wsserver

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
)

const (
	upgrade_ = "HTTP/1.1 101 Switching Protocols\r\n" +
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
const (
	Cont  = 0
	Txt   = 1
	Bin   = 2
	Close = 8
	Ping  = 9
	Pong  = 0xa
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

type Bound struct {
	B, E int
}

func Frame(buf []byte) (fin bool, op byte, payload Bound, consumed int) {
	if len(buf) < 6 || buf[1]&0b10000000 != 0b10000000 {
		return
	}
	buf[1] ^= 0b10000000
	var mask [4]byte
	fin = buf[0]&0b10000000 == 0b10000000
	op = buf[0] & 0b00001111
	plLen := int(buf[1] & 0b01111111)
	switch plLen {
	case 126:
		plLen = int(binary.BigEndian.Uint16(
			buf[2:4],
		))
		consumed = 8 + plLen
		if len(buf) < consumed {
			return
		}
		copy(mask[:], buf[4:8])
		for i := 0; i < plLen; i++ {
			buf[i+4] = buf[i+8] ^ mask[i&0b11]
		}
		payload = Bound{4, 4 + plLen}
	case 127:
		plLen = int(binary.BigEndian.Uint64(
			buf[2:10],
		))
		consumed = 14 + plLen
		if len(buf) < consumed {
			return
		}
		copy(mask[:], buf[10:14])
		for i := 0; i < plLen; i++ {
			buf[i+10] = buf[i+14] ^ mask[i&0b11]
		}
		payload = Bound{10, 10 + plLen}
	default:
		consumed = 6 + plLen
		if len(buf) < consumed {
			return
		}
		if op == 0b1001 {
			buf[0] ^= 0b0011
		}
		copy(mask[:], buf[2:6])
		for i := 0; i < plLen; i++ {
			buf[i+2] = buf[i+6] ^ mask[i&0b11]
		}
		payload = Bound{2, 2 + plLen}
	}
	return
}
