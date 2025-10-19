## ssl
`openssl req -x509 -newkey rsa:4096 -nodes -keyout key.pem -out cert.pem -days 365 -subj "/CN=localhost"`

## server.go
```go
package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"runtime"
	"time"

	"github.com/xtaci/smux"
)

const Token = "wewokdetok"

func init() {
	runtime.GOMAXPROCS(1)
}

func main() {
	cert, err := tls.LoadX509KeyPair("./cert.pem", "./key.pem")
	if err != nil {
		panic(err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	ln, err := tls.Listen("tcp", ":8080", tlsConfig)
	if err != nil {
		panic(err)
	}

	fmt.Println("🔒 Secure smux server listening on :8080")

	for {
		conn, err := ln.Accept()
		if err != nil {
			panic(err)
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	token, _ := reader.ReadString('\n')
	if token != Token+"\n" {
		conn.Write([]byte("invalid token\n"))
		return
	}

	conn.Write([]byte("auth ok\n"))
	session, err := smux.Server(conn, nil)
	if err != nil {
		return
	}

	for {
		stream, err := session.AcceptStream()
		if err != nil {
			return
		}
		go handleStream(stream)
	}

}

func handleStream(s *smux.Stream) {
	defer s.Close()

	buf := make([]byte, 1024)
	err := s.SetReadDeadline(time.Now().Add(5 * time.Second))
	if err != nil {
		panic(err)
	}

	n, _ := s.Read(buf)
	msg := string(buf[:n])
	response := fmt.Sprintf("[Echo] %s", msg)
	s.Write([]byte(response))
	log.Printf("stream %d processed message : %q", s.ID(), msg)
}
```

## client.go
```go
package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"runtime"
	"sync"
	"time"

	"github.com/xtaci/smux"
)

const Token = "wewokdetok"

func init() {
	runtime.GOMAXPROCS(1)
}

func main() {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
	}

	conn, err := tls.Dial("tcp", "127.0.0.1:8080", tlsConfig)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Fprintf(conn, "%s\n", Token)
	status, _ := bufio.NewReader(conn).ReadString('\n')
	if status != "auth ok\n" {
		panic("auth failed")
	}

	session, err := smux.Client(conn, nil)
	if err != nil {
		panic(err)
	}

	var wg sync.WaitGroup
	for i := range 10000 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sendStream(i, session)
		}(i)
	}
	wg.Wait()
}

func sendStream(id int, s *smux.Session) {
	stream, err := s.OpenStream()
	if err != nil {
		panic(err)
	}
	defer stream.Close()

	err = stream.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err != nil {
		panic(err)
	}

	msg := fmt.Sprintf("Hello from stream %d at %s\n", id, time.Now().Format(time.RFC3339))
	fmt.Fprintf(stream, "%s", msg)

	reply, _ := io.ReadAll(stream)
	log.Printf("stream %d reply : %s", id, reply)
}
```
