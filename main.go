package main

import (
	"fmt"
	"log"
	"net"
)

type Message struct {
	from    string
	payload []byte
}

type server struct {
	listenAddr string
	ln         net.Listener
	quitch     chan struct{}
	msg        chan Message
}

func NewServer(listenAddr string) *server {
	return &server{
		listenAddr: listenAddr,
		quitch:     make(chan struct{}),
		msg:        make(chan Message, 50),
	}
}

func (s *server) Start() error {
	ln, err := net.Listen("tcp", s.listenAddr)
	if err != nil {
		return err
	}
	defer ln.Close()
	s.ln = ln
	go s.acceptloop()
	<-s.quitch
	close(s.msg)
	return nil
}

func (s *server) acceptloop() error {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			fmt.Println("Error accepting connection", err)
			continue
		}
		go s.readloop(conn)
	}
}

func (s *server) readloop(conn net.Conn) error {

	defer conn.Close()
	buf := make([]byte, 2048)

	for {
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Println("Error reading from connection", err)
			continue
		}
		s.msg <- Message{
			from:    conn.RemoteAddr().String(),
			payload: buf[:n]}
	}

}

func main() {
	server := NewServer(":3000")

	go func() {
		for msg := range server.msg {
			fmt.Println("Message from", msg.from, ":", string(msg.payload))
		}
	}()
	log.Fatal(server.Start())
}
