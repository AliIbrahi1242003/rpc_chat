
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"os"
	"strings"
	"time"
)

type Message struct {
	Sender string
	Body   string
	Time   time.Time
	System bool
}

type ClientHandler struct {
	id string
}

func (ch *ClientHandler) Receive(m Message, ack *bool) error {
	*ack = true
	t := m.Time.Format("15:04:05")
	if m.System {
		fmt.Printf("[SYSTEM %s] %s\n", t, m.Body)
	} else {
		fmt.Printf("[%s %s] %s\n", m.Sender, t, m.Body)
	}
	return nil
}

type JoinArgs struct {
	ID   string
	Addr string
}
type JoinReply struct {
	History []Message
}
type SendArgs struct {
	ID  string
	Msg string
}
type SendReply struct{}

func startLocalRPC(id, addr string) (net.Listener, error) {
	server := rpc.NewServer()
	handler := &ClientHandler{id: id}
	if err := server.Register(handler); err != nil {
		return nil, err
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				log.Printf("client listener accept error: %v", err)
				return
			}
			go server.ServeConn(conn)
		}
	}()
	return l, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run client.go <id> <callback-port>")
		fmt.Println("Example: go run client.go ali 6001")
		return
	}
	id := os.Args[1]
	port := os.Args[2]
	callbackAddr := "localhost:" + port

	ln, err := startLocalRPC(id, callbackAddr)
	if err != nil {
		log.Fatalf("start local rpc err: %v", err)
	}
	defer ln.Close()

	srv, err := rpc.Dial("tcp", "localhost:5000")
	if err != nil {
		log.Fatalf("cannot dial server: %v", err)
	}
	defer srv.Close()

	var jr JoinReply
	err = srv.Call("ChatServer.Join", JoinArgs{ID: id, Addr: callbackAddr}, &jr)
	if err != nil {
		log.Fatalf("join failed: %v", err)
	}

	fmt.Println("----- Chat history -----")
	for _, m := range jr.History {
		t := m.Time.Format("15:04:05")
		if m.System {
			fmt.Printf("[SYSTEM %s] %s\n", t, m.Body)
		} else {
			fmt.Printf("[%s %s] %s\n", m.Sender, t, m.Body)
		}
	}
	fmt.Println("------------------------")
	fmt.Println("Type message then Enter. /exit to quit.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		ok := scanner.Scan()
		if !ok {
			break
		}
		txt := strings.TrimSpace(scanner.Text())
		if txt == "" {
			continue
		}
		if txt == "/exit" {
			fmt.Println("bye")
			return
		}
		var sr SendReply
		err = srv.Call("ChatServer.SendMessage", SendArgs{ID: id, Msg: txt}, &sr)
		if err != nil {
			log.Printf("send failed: %v", err)
		} else {
			fmt.Printf("[you %s] %s\n", time.Now().Format("15:04:05"), txt)
		}
	}
}
