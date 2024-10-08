package main

import (
	strcts "Net-Cat/structs"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
)

func main() {
	r := strcts.NewRoom()
	go r.Run()

	var port string

	if len(os.Args) < 2 {
		port = ":8989"
	} else if len(os.Args) > 2 {
		fmt.Println("[USAGE]: go run main.go <port>")
		os.Exit(0)
	} else {
		port = os.Args[1]

		if port[0] != ':' {
			port = ":" + port
		}
	}

	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Unable to start server: %s", err.Error())
	}

	defer listener.Close()
	log.Printf("Server started on " + port)

	// Channel to listen for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)

	go func() {
		<-sigChan
		fmt.Println("\nShutting down server...")

		clearFile("log.txt")

		os.Exit(0)
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %s", err.Error())
			continue
		}
		go func(conn net.Conn) { // Create a new goroutine for each client
			clientChan := make(chan *strcts.Client)
			go r.NewClient(conn, clientChan)
			c := <-clientChan // This now blocks *only* the current goroutine

			if c != nil {
				log.Printf("Number of allowed connections: %d", strcts.MaxConn)
				log.Printf("Number of active connections: %d", len(r.Members))
				go c.ReadInput()
			}
		}(conn)
	}
}

func clearFile(fileName string) error {
	file, err := os.OpenFile(fileName, os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	return nil
}
