package netcat

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

type Client struct {
	conn     net.Conn
	nick     string
	room     *room
	messages chan<- message
}

func (c *Client) ReadInput() {
	defer func() {
		c.conn.Close()
		c.room.RemoveClient(c)
	}()

	reader := bufio.NewReader(c.conn)

	logs, err := os.ReadFile("log.txt")
	if err != nil {
		fmt.Println("Error reading log file, client will be disconnected: ", err)
		c.conn.Close()
	}
	c.conn.Write(logs)

	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading message: ", err)
			c.conn.Close()
			return
		}

		msg = strings.Trim(msg, "\r\n")
		msg = strings.TrimSpace(msg)

		timeSent := time.Now().Format("2006-01-02 15:04")

		fmt.Printf("Messaged logged at [%s] from user [%s] with IP address [%s]: %s \n", timeSent, c.nick, c.conn.RemoteAddr().String(), msg)

		c.messages <- message{
			timeSent: time.Now().Format("2006-01-02 15:04"),
			client:   c,
			message:  msg,
		}
	}
}

func (c *Client) msg(msg string) {
	c.conn.Write([]byte("\n> " + msg + "\n"))
}
