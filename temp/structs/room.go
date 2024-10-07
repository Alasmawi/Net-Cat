package netcat

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

type room struct {
	Members  map[net.Addr]*Client
	messages chan message
}

func NewRoom() *room {
	return &room{
		Members:  make(map[net.Addr]*Client),
		messages: make(chan message),
	}
}

func (r *room) Run() {
	for msg := range r.messages {
		r.msg(msg.client, msg.timeSent, msg.message)
	}
}

const maxConn = 2

func (r *room) broadcast(sender *Client, msg string) {
	for addr, m := range r.Members {
		if sender.conn.RemoteAddr() != addr {
			m.msg(msg)
		}
	}
}

func (r *room) NewClient(conn net.Conn, clientChan chan<- *Client) {
	go func() {
		log.Printf("New client has joined: %s", conn.RemoteAddr().String())
		// Check if room is full
		if len(r.Members) >= maxConn {
			conn.Write([]byte("Room is full\n"))
			conn.Close()
			log.Printf("Room is full, client has been disconnected: %s", conn.RemoteAddr().String())
			clientChan <- nil
			return
		}
		// Return mascot to client
		mascot, err := os.ReadFile("mascot.txt")
		if err != nil {
			fmt.Println("Error reading mascot file, client will be disconnected: ", err)
			conn.Close()
			clientChan <- nil
			return
		}
		conn.Write(mascot)
		// Get nickname from client
		nickHolder, err := bufio.NewReader(conn).ReadString('\n')
		nickHolder = strings.Trim(nickHolder, "\r\n")
		if !nickCheck(r, nickHolder) {
			nickHolder = ""
		}
		if err != nil || len(nickHolder) < 1 {
			conn.Write([]byte("invalid username, you will be disconnected\n"))
			conn.Close()
			log.Printf("Error reading nickname, client will be disconnected: %s", conn.RemoteAddr().String())
			clientChan <- nil
			return
		}

		c := &Client{
			conn:     conn,
			nick:     nickHolder,
			room:     r,
			messages: r.messages,
		}
		r.Members[conn.RemoteAddr()] = c
		clientChan <- c
	}()
}

func (r *room) msg(c *Client, timeSent string, msg string) {
	if len(msg) < 1 {
		c.msg("message must be at least one ASCII character")
		return
	}

	r.broadcast(c, timeSent+" "+c.nick+": "+msg)

	str := timeSent + " " + c.nick + ": " + msg
	file, err := os.OpenFile("log.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening log file: ", err)
		os.Exit(0)
	}

	defer file.Close()

	_, err = file.WriteString(str + "\n")
	if err != nil {

		fmt.Println("Error writing to log file: ", err)

		os.Exit(0)
	}
}

// New method to remove a client from the members map
func (r *room) RemoveClient(c *Client) {
	delete(r.Members, c.conn.RemoteAddr())
	log.Printf("Client %s has disconnected: %s", c.nick, c.conn.RemoteAddr().String())
	if c.nick != "" {
		r.broadcast(c, fmt.Sprintf("%s has left the room", c.nick))
	}
}

func nickCheck(r *room, nick string) bool {
	if !asciiChck(nick) {
		return false
	}
	for _, member := range r.Members {
		if member.nick == nick {
			return false
		}
	}
	return true
}
