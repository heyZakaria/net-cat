TCP Chat — NetCat Clone

A **Go-based TCP chat application** that recreates the core behavior of **NetCat (nc)** using a **client–server architecture**.  
Multiple clients can connect to a single server and communicate in a real-time group chat.

<a href="https://www.youtube.com/watch?v=0hW5nc-bw-k"> <img width="1280" height="720" alt="image" src="https://github.com/user-attachments/assets/30ad3e79-ff00-401e-b1b3-2e6be025a27a" /></a>

This project simulates **NetCat in server mode**, enabling:
- Multiple TCP clients
- Real-time message broadcasting
- User identification
- Connection management

  
Prerequisites
- Go installed (`go1.20+` recommended)
- `nc` (NetCat) installed


Run the Server
```bash
cd net-cat
go run main.go (default Port is 1234)
OR
go run main.go $port
```

Open another terminal:

```
nc localhost 1234
```
The program will ask you about your name
Username Rules Allowed: 
- A–Z, a–z, -
- No spaces or numbers
- Use - to join anonymously


Done By:
- [Zakaria Abdelali](https://github.com/heyZakaria)
- [Abdelouahab Khiri](https://github.com/khirAbdelouahab)
