package netcat

type message struct {
	client   *Client
	timeSent string
	message  string
}
