package main

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"log"
	"time"

	hr "github.com/birowo/httprequest"
	"github.com/panjf2000/gnet/v2"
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

	Cont = iota
	Txt
	Bin
	Close = iota + 8
	Ping
	Pong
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
	B, E uint64
}

func Frame(buf []byte) (fin bool, op byte, payload Bound, consumed uint64) {
	if buf[1]&0b10000000 != 0b10000000 {
		return
	}
	buf[1] ^= 0b10000000
	var mask [4]byte
	fin = buf[0]&0b10000000 == 0b10000000
	op = buf[0] & 0b00001111
	plL := uint64(buf[1] & 0b01111111)
	switch plL {
	case 126:
		plL = uint64(binary.BigEndian.Uint16(buf[2:4]))
		copy(mask[:], buf[4:8])
		for i := uint64(0); i < plL; i++ {
			buf[i+4] = buf[i+8] ^ mask[i&0b11]
		}
		payload = Bound{4, 4 + plL}
		consumed = 8 + plL
	case 127:
		plL = binary.BigEndian.Uint64(buf[2:10])
		copy(mask[:], buf[10:14])
		for i := uint64(0); i < plL; i++ {
			buf[i+10] = buf[i+14] ^ mask[i&0b11]
		}
		payload = Bound{10, 10 + plL}
		consumed = 14 + plL
	default:
		if op == 0b1001 {
			buf[0] ^= 0b0011
		}
		copy(mask[:], buf[2:6])
		for i := uint64(0); i < plL; i++ {
			buf[i+2] = buf[i+6] ^ mask[i&0b11]
		}
		payload = Bound{2, 2 + plL}
		consumed = 6 + plL
	}
	return
}

var client = []byte(`
<!DOCTYPE html>
<html>
<body>

  <input id="pesan" type="text" placeholder="Ketik pesan">
  <button id="btnKirim" onclick="kirim()" disabled>Kirim</button>
  <ul id="log"></ul>

  <script>
    const ws = new WebSocket("ws://localhost:8080/ws");
    const log = document.getElementById("log");
    const btnKirim = document.getElementById("btnKirim");

    function tulisLog(teks) {
      log.innerHTML += ` + "`" + `<li>${teks}</li>` + "`" + `;
    }

    ws.onopen = () => {
      btnKirim.disabled = false;
      tulisLog("Terhubung ke server");
    };

    ws.onmessage = (event) => {
      tulisLog("Server: " + event.data);
    };

    ws.onclose = () => {
      btnKirim.disabled = true;
      tulisLog("Koneksi terputus");
    };

    ws.onerror = () => {
      btnKirim.disabled = true;
      tulisLog("Terjadi error koneksi");
    };

    function kirim() {
      const input = document.getElementById("pesan");
      ws.send(input.value);
      tulisLog("Anda: " + input.value);
      input.value = "";
    }
  </script>

</body>
</html>
`)

type Server struct {
	gnet.BuiltinEventEngine
}

// Called whenever data is received.
func (s *Server) OnTraffic(c gnet.Conn) gnet.Action {
	// Retrieve all currently available bytes.
	buf, err := c.Peek(c.InboundBuffered())
	if err != nil {
		log.Printf("read error: %v", err)
		return gnet.Close
	}
	if len(buf) == 0 {
		return gnet.None
	}

	ctx := c.Context()
	if ctx != nil {
		_, op, pl, consumed := Frame(buf)
		if (op == Close || pl == Bound{}) {
			println("ws closed")
			return gnet.Close
		}
		c.Write(buf[:pl.E])
		c.Discard(int(consumed))
		return gnet.None
	}
	sWsK := hr.KV{[]byte("Sec-WebSocket-Key"), nil}
	_, path, _, _, incomplete, _, consumed, err := hr.Parse(buf, &sWsK)
	if err != nil {
		log.Println(err)
		return gnet.Close
	}
	if incomplete {
		return gnet.None
	}

	var sWsKv SWsK
	copy(sWsKv[:], sWsK.V)
	path_ := [...]byte{' ', ' ', ' '}
	copy(path_[:], buf[path.Bgn:path.End])
	c.Discard(consumed)
	switch path_ {
	case [...]byte{'/', ' ', ' '}:
		cl := hr.ContentLength(len(client))
		date := hr.Date()
		response := [][]byte{
			hr.StatusOK,
			date[:],
			[]byte("text/html; charset=utf-8\r\n"),
			[]byte("Connection: Keep-Alive\r\n"),
			cl[:],
			[]byte("\r\n"),
			client,
		}
		c.AsyncWritev(response, nil)
	case [...]byte{'/', 'w', 's'}:
		upgrade := Upgrade(sWsKv)
		fmt.Printf("xxx: %q\n%q\n", sWsK, upgrade)
		c.AsyncWrite(upgrade[:], nil)
		c.SetContext(struct{}{})
	}
	return gnet.None
}
func main() {
	sWsK := []byte("dGhlIHNhbXBsZSBub25jZQ==")
	if len(sWsK) != SWsKLen {
		return
	}
	hdr := Upgrade(SWsK(sWsK))
	println(string(hdr[:]))
	println(string(hdr[ugLen_:ugLen-rnrnLen]) == "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=")

	gnet.Run(
		&Server{},
		"tcp://:8080",
		gnet.WithMulticore(true),
		gnet.WithTCPNoDelay(
			gnet.TCPNoDelay,
		), gnet.WithTCPKeepAlive(
			60*time.Second,
		),
	)
}
