package netcat

import (
	"log"
	"regexp"
)

func englishChck(strToCheck string) bool {
	eng := regexp.MustCompile(`^[ -~]*$`)

	return eng.MatchString(strToCheck)
}

func nickChecker(r *room, nick string, c *Client) bool {
	if !nickExstCheck(r, nick) {
		c.conn.Write([]byte("> Nickname taken, you will be disconnected\n"))
		c.conn.Close()
		log.Printf("Nickname unavailable, client will be disconnected: %s", c.conn.RemoteAddr().String())
		return false
	} else if !englishChck(nick) {
		c.conn.Write([]byte("> Nickname must be ASCII, you will be disconnected\n"))
		c.conn.Close()
		log.Printf("Non-ASCII nickname, client will be disconnected: %s", c.conn.RemoteAddr().String())
		return false
	} else if len(nick) < 1 || len(nick) > 20 {
		c.conn.Write([]byte("> Invalid nickname (must be letters, numbers, and 1-20 characters long), you will be disconnected\n"))
		c.conn.Close()
		log.Printf("Nickname unavailable, client will be disconnected: %s", c.conn.RemoteAddr().String())
		return false
	}
	return true
}

func nickExstCheck(r *room, nick string) bool {
	for _, member := range r.Members {
		if member.nick == nick {
			return false
		}
	}
	return true
}
