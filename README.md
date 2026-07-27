# Net-Cat

A TCP chat server written in Go, in the spirit of the classic Unix `nc` (netcat) tool used as a chat relay. Clients connect over a raw TCP socket, pick a nickname, and exchange line-based text messages that are broadcast to everyone else currently connected.

## About the exercise

This is the `net-cat` project from the 01-edu / Reboot01 piscine: re-implement the server side of `netcat`'s chat mode (as in `nc -l <port>` fanning a connection out to multiple clients) using Go's `net` package directly — handling concurrent connections, per-client state, and a shared broadcast room without a higher-level chat/messaging framework.

## How it works

- `main.go` starts a single `room` (`go r.Run()`), opens a `net.Listen("tcp", port)` listener (default port `8989`, or a port given as the single CLI argument), and spawns a goroutine per accepted connection.
- Each new connection is handed to `room.NewClient`, which enforces a maximum of `MaxConn = 2` simultaneous members, sends the ASCII-art mascot from `mascot.txt`, prompts for and validates a nickname (ASCII, 1-20 characters, unique in the room), and only then registers the `Client` in the room's `Members` map (guarded by a `sync.Mutex`).
- Once joined, `Client.ReadInput` first replays the contents of `log.txt` (chat history) to the new client, then loops reading newline-terminated messages and forwards each as a `message` struct over a channel to the room's `Run` loop.
- The room's `Run` loop serializes all incoming messages, validates them (non-empty, printable ASCII via `structs/checks.go`), broadcasts each to every other connected member, and appends a timestamped line to `log.txt`.
- On `SIGINT`, the server clears `log.txt` and exits.

## Tech stack

- Go 1.23 (`go.mod`: `module Net-Cat`)
- Standard library only: `net`, `bufio`, `sync`, `os/signal`, `regexp`, `time` — no external dependencies

## Project structure

```
main.go                 # entry point: TCP listener, connection accept loop, signal handling
mascot.txt              # ASCII-art banner shown to newly connected clients
log.txt                 # chat history log (replayed to new clients, cleared on shutdown)
structs/
  room.go                # room state, member map, broadcast + logging logic
  client.go                # per-connection Client type and its read loop
  message.go                # message struct passed from clients to the room
  checks.go                  # nickname/message validation (ASCII check, uniqueness, length)
go.mod                  # module Net-Cat, go 1.23
```

Note: the repository also contains a `temp/` directory with a duplicate copy of the same files (plus Windows `Zone.Identifier` artifacts) — leftover from the original working copy rather than part of the program itself.

## Build & run

```sh
go run main.go            # listens on :8989 by default
go run main.go 8989       # or an explicit port
```

Connect with a raw TCP client, e.g.:

```sh
nc localhost 8989
```
