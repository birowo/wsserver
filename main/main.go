package main

import (
	"fmt"
	"log"
	"time"

	hr "github.com/birowo/httprequest"
	ws "github.com/birowo/wsserver"
	"github.com/panjf2000/gnet/v2"
)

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
		_, op, pl, consumed := ws.Frame(buf)
		if (op == ws.Close || pl == ws.Bound{}) {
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

	var sWsKv ws.SWsK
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
		upgrade := ws.Upgrade(sWsKv)

		fmt.Printf("xxx: %q\n%q\n", sWsK, upgrade)
		c.AsyncWrite(upgrade[:], nil)
		c.SetContext(struct{}{})
	}
	return gnet.None
}
func main() {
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
