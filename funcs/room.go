package NetChat

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

func SendMessageChat(sender ClientInfo, MessageContent []byte) {
	currentTime := time.Now().Format("2006-01-02 15:04:05")
	Prompt := "\n[" + currentTime + "][" + sender.Name + "]:"
	MessageContent = []byte(CheckMessage(string(MessageContent)))
	TextMessage := Prompt + string(MessageContent) + "\n"
	ln := len(Prompt)
	BroadcastMessage(sender, []byte(TextMessage), ln)

	// +1 is for Enter charcter
	if len(TextMessage) > ln+1 {
		SaveChatHistory([]byte(TextMessage))
	}
}

// This is just for chat messages
func CheckMessage(s string) string {
	newStr := ""
	for i := 0; i < len(s); i++ {
		if s[i] >= 32 && s[i] <= 126 || s[i] == '\n' {
			newStr += string(s[i])
		}
	}
	newStr = strings.TrimSpace(newStr)
	return newStr
}

// This is to check if name is valide

func CheckName(s string) bool {
	// (-) for anonymose use or dash inside name but no empty name no space inside name
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !((s[i] >= 65 && s[i] <= 90 || s[i] >= 97 && s[i] <= 122) || s[i] == 45) {
			return false
		}
	}

	return true
}

func BroadcastMessage(sender ClientInfo, MessageContent []byte, ln int) {
	check := false

	if len(MessageContent) > ln {
		for i := ln; i < len(MessageContent); i++ {
			if MessageContent[i] > 32 && MessageContent[i] < 127 {
				check = true
				break
			}
		}

		if check {
			for i := 0; i < len(Clients); i++ {
				if sender != Clients[i] {
					Clients[i].Conn.Write(MessageContent)
				}
			}
		}
	}
}

func ClientPrompt(sender ClientInfo, target bool) {
	currentTime := time.Now().Format("2006-01-02 15:04:05")
	if !target{
		Prompt := "[" + currentTime + "][" + sender.Name + "]:"
		sender.Conn.Write([]byte(Prompt))
		return
	} 
	for i := 0; i < len(Clients); i++ {
		Prompt := "[" + currentTime + "][" + Clients[i].Name + "]:"

		Clients[i].Conn.Write([]byte(Prompt))

	}
}

func ClientJoin(ClientJoin ClientInfo) bool {
	if AddConection(ClientJoin) {

		message := "\n" + ClientJoin.Name + " has joined our chat...     \n"

		BroadcastMessage(ClientJoin, []byte(message), 1)

		LogsHistory([]byte(message))

		return true
	}
	return false
}

func ClientLeft(ClientOut ClientInfo, conn net.Conn) {
	message := "\n" + ClientOut.Name + " has left our chat...     \n"

	BroadcastMessage(ClientOut, []byte(message), 1)
	LogsHistory([]byte(message))
	RemoveClient(ClientOut)
	fmt.Println(conn.RemoteAddr(), "Connection is OUT")
}

func LogsHistory(Message []byte) {
	var m sync.Mutex

	m.Lock()
	defer m.Unlock()
	filename := ""

	if len(os.Args) == 2 {
		p := os.Args[1]
		filename = "logs_history_" + p + ".txt"
	} else {
		filename = "logs_history_1234.txt"
	}
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		log.Println("OPEN FILE Error", err.Error())
	}

	defer f.Close()

	if _, err = f.Write(Message); err != nil {
		log.Println("Write to FILE Error", err.Error())
	}
}

func SaveChatHistory(Message []byte) {
	var m sync.Mutex
	m.Lock()
	defer m.Unlock()

	filename := ""

	if len(os.Args) == 2 {
		p := os.Args[1]
		filename = "chat_history_" + p + ".txt"
	} else {
		filename = "chat_history_1234.txt"
	}

	f, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		log.Println("OPEN chat_history FILE Error", err.Error())
	}

	defer f.Close()

	if _, err = f.Write(Message); err != nil {
		log.Println("Write to  chat_history  FILE ", err.Error())
	}
}
