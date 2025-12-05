


package main

import (
	"errors"
	"log"
	"net"
	"net/rpc"
	"sync"
	"time"
)


type Message struct {
	Sender string
	Body   string
	Time   time.Time
	System bool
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

type HistArgs struct{}
type HistReply struct {
	History []Message
}

type ChatServer struct {
	mu       sync.Mutex
	clients  map[string]*rpc.Client 
	history  []Message
	msgChan  chan Message
}

func NewChatServer() *ChatServer {
	s := &ChatServer{
		clients: make(map[string]*rpc.Client),
		history: make([]Message, 0),
		msgChan: make(chan Message, 100),
	}
	go s.worker()
	return s
}

func (s *ChatServer) worker() {
	for m := range s.msgChan {
		
		s.mu.Lock()
		copyClients := make(map[string]*rpc.Client, len(s.clients))
		for id, c := range s.clients {
			copyClients[id] = c
		}
		s.mu.Unlock()

		for id, client := range copyClients {
			if id == m.Sender {
				continue 
			}
			var ack bool
			err := client.Call("ClientHandler.Receive", m, &ack)
			if err != nil {
				log.Printf("send to %s failed: %v — removing\n", id, err)
				
				s.mu.Lock()
				if s.clients[id] != nil {
					_ = s.clients[id].Close()
					delete(s.clients, id)
				}
				s.mu.Unlock()
			}
		}
	}
}

func (s *ChatServer) Join(args JoinArgs, reply *JoinReply) error {
	if args.ID == "" || args.Addr == "" {
		return errors.New("id and addr required")
	}

	client, err := rpc.Dial("tcp", args.Addr)
	if err != nil {
		return err
	}

	s.mu.Lock()

	if old, ok := s.clients[args.ID]; ok {
		_ = old.Close()
	}
	s.clients[args.ID] = client

	reply.History = make([]Message, len(s.history))
	copy(reply.History, s.history)
	s.mu.Unlock()

	
	info := Message{
		Sender: args.ID,
		Body:   "User [" + args.ID + "] joined",
		Time:   time.Now(),
		System: true,
	}

	s.mu.Lock()
	s.history = append(s.history, info)
	s.mu.Unlock()

	select {
	case s.msgChan <- info:
	default:
		go func(m Message) { s.msgChan <- m }(info)
	}
	return nil
}

func (s *ChatServer) SendMessage(args SendArgs, reply *SendReply) error {
	if args.ID == "" || args.Msg == "" {
		return errors.New("id and msg required")
	}
	m := Message{
		Sender: args.ID,
		Body:   args.Msg,
		Time:   time.Now(),
		System: false,
	}

	s.mu.Lock()
	s.history = append(s.history, m)
	s.mu.Unlock()

	select {
	case s.msgChan <- m:
	default:
		go func(mm Message) { s.msgChan <- mm }(m)
	}
	return nil
}

func (s *ChatServer) GetHistory(_ HistArgs, reply *HistReply) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	reply.History = make([]Message, len(s.history))
	copy(reply.History, s.history)
	return nil
}

func main() {
	srv := NewChatServer()
	rpc.Register(srv)

	l, err := net.Listen("tcp", ":5000")
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}
	log.Println("server listening on :5000")

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("accept err: %v", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
