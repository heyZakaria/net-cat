package NetChat

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

type ClientInfo struct {
	Name string
	Conn net.Conn
}

var (
	Clients       []ClientInfo
	MaxConections = 10
)

func (s *Server) NewClient(conn net.Conn) {
	defer conn.Close()

	client := &ClientInfo{
		Conn: conn,
	}

	//label
start:

	// we check if name is valide && len of name

	x := CheckName(WelcomeClientName(client))
	if !x {
		conn.Write([]byte("Invalid Name try again\n"))
		goto start
	}
	// we check if name is available

	for _, v := range Clients {
		if client.Name == v.Name {

			conn.Write([]byte("This name is already taken\n"))
			goto start
		}
	}

	if !ClientJoin(*client) {
		conn.Write([]byte("You can't Join to this room\n"))
		return
	}

	fmt.Println("New Connection to the server : ", conn.RemoteAddr())

	filename := ""

	if len(os.Args) == 2 {
		p := os.Args[1]
		filename = "chat_history_" + p + ".txt"
	} else {
		filename = "chat_history_1234.txt"
	}

	history, err := os.ReadFile(filename)
	if err != nil {
		log.Println("OPEN chat_history FILE ", err.Error())
	}

	conn.Write(history)

	buf := make([]byte, 2048)
	target := true
	for {

		ClientPrompt(*client, target)

		length, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				fmt.Println("read error : ", err)
			}

			client := FindClient(conn)
			ClientLeft(*client, conn)

			return
		}
		message := string(buf[:length])
		message = CheckMessage(message)
		if message == "" {
			target = false
			continue
		}
		target = true
		client := FindClient(conn)
		SendMessageChat(*client, []byte(message))

	}
}

func AddConection(client ClientInfo) bool {
	if len(Clients)+1 <= MaxConections {
		Clients = append(Clients, client)
		return true
	} else {
		return false
	}
}

func FindClient(conn net.Conn) *ClientInfo {
	for _, v := range Clients {
		if v.Conn == conn {
			return &v
		}
	}
	return nil
}

func RemoveClient(client ClientInfo) {
	for i := 0; i < len(Clients); i++ {
		if Clients[i] == client {
			Clients = append(Clients[:i], Clients[i+1:]...)
		}
	}
}
