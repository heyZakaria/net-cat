package main

import (
	"fmt"
	"os"
	"strconv"

	NetChat "NetCat/funcs"
)

func main() {
	var p string
	if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}
	if len(os.Args) == 2 {
		p = os.Args[1]
		port, err := strconv.Atoi(p)
		if err != nil {
			fmt.Println("please enter a valid port")
			return
		} else {
			if port < 1024 || port > 65535 {
				fmt.Println("please enter a valid- port < 1024 || port > 65535")

				return
			}
		}
	} else {
		p = "1234"
	}
	fmt.Println("server on port :" + p + " start... ")
	server := NetChat.NewServer("127.0.0.1:" + p)
	server.Start()
}

// remove file when the server is closed
