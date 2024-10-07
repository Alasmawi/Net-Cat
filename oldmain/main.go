package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	//"time"
)

const (
	maxConn = 10
)

type Message struct {
	from    string
	payload []byte
}
type User struct {
	conn net.Conn
	name string
}

type Server struct {
	listenAddr string           // address to listen on
	ln         net.Listener     // listener for incoming connections
	quitch     chan struct{}    // channel for quiting
	msg        chan Message     // channel for messages
	users      map[string]*User // map of users by name
	counter    int
	mu         sync.Mutex
	// msgHistory map[net.Addr][]Message
}

func NewServer(listenAddr string) *Server {
	return &Server{
		listenAddr: listenAddr,
		quitch:     make(chan struct{}),
		msg:        make(chan Message, 50),
		users:      make(map[string]*User),
		counter:    0,
	}
}

func (s *Server) Start() error {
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

func (s *Server) acceptloop() error {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			fmt.Println("Error accepting connection", err)
			continue
		}
		s.counter++
		if s.counter <= maxConn {
			go s.handleConnection(conn)
		} else {
			fmt.Println("Connection limit reached")
		}
	}
}

// accept user connection and add user
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Read the user's name
	var name string
	fmt.Fprint(conn, "Enter your name: ")
	fmt.Fscanln(conn, &name)

	user := &User{conn: conn, name: name}

	s.mu.Lock()
	s.users[name] = user
	s.mu.Unlock()

	fmt.Printf("User %s has joined the session\n", name)

	// here we manage the user text input
	// ...

	//

	// Handle user disconnection
	s.mu.Lock()
	delete(s.users, name)
	s.mu.Unlock()

	fmt.Printf("User %s has left the session\n", name)
}

func (s *Server) readloop(conn net.Conn) error {

	defer conn.Close()
	buf := make([]byte, 2048)

	for {
		/*when user disconnects no error should occur
		and others should not be disconnected*/
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Println("Error while reading: ", err)
			continue
		}

		// msg := buf[:n]

		// fmt.Println(string(msg))

		s.msg <- Message{
			from:    conn.RemoteAddr().String(),
			payload: buf[:n]}

		conn.Write([]byte("thank you for your message\n"))
	}
}

func main() {
	var server *Server

	if len(os.Args) < 2 {
		server = NewServer(":8989")
	} else if len(os.Args) > 2 {
		fmt.Println("[USAGE]: go run main.go <port>")
		os.Exit(0)
	} else {
		server = NewServer(":" + os.Args[1])
	}

	fmt.Print("Listening on the port ", server.listenAddr[1:])

	go func() {
		for msg := range server.msg {
			fmt.Println("Message from", msg.from, ":", string(msg.payload))
		}
	}()
	log.Fatal(server.Start())
}
