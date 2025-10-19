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
