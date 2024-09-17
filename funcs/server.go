package NetChat

import (
	"fmt"
	"net"
	"strings"
)

const (
	Welcome = "Welcome to TCP-Chat!\n         _nnnn_\n" +
		"        dGGGGMMb\n" +
		"       @p~qp~~qMb\n" +
		"       M|@||@) M|\n" +
		"       @,----.JM|\n" +
		"      JS^\\__/  qKL\n" +
		"     dZP        qKRb\n" +
		"    dZP          qKKb\n" +
		"   fZP            SMMb\n" +
		"   HZM            MMMM\n" +
		"   FqM            MMMM\n" +
		" __| \".        |\\dS\"qML\n" +
		" |    `.       | `' \\Zq\n" +
		"_)      \\.___.,|     .'\n" +
		"\\____   )MMMMMP|   .'\n" +
		"     `-'       `--'\n" +
		"[ENTER YOUR NAME]: "
)

type Server struct {
	ListenerAddr string
	ln           net.Listener
}

func NewServer(listenrAddr string) *Server {
	return &Server{
		ListenerAddr: listenrAddr,
	}
}

func (s *Server) Start() {
	ln, err := net.Listen("tcp", s.ListenerAddr)
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	s.ln = ln
	s.Accept()
}

func (s *Server) Accept() {
	for {

		conn, err := s.ln.Accept()
		if err != nil {
			fmt.Println("accept error : ", err)
			continue
		}

		go s.NewClient(conn)
	}
}

func WelcomeClientName(client *ClientInfo) string {
	buffer := make([]byte, 1024)
	client.Conn.Write([]byte(Welcome))
	length, err := client.Conn.Read(buffer)
	if err != nil {
		client.Conn.Write([]byte("there is a problem "))
		return ""
	}
	if length > 0 {
		client.Name = strings.TrimSpace(string(buffer[:length-1]))
	}

	return client.Name
}
