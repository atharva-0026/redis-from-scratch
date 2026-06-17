package main

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type entry struct {
	value     string
	expiresAt time.Time
	hasExpiry bool
}

var store = map[string]entry{}
var mu sync.Mutex

func main() {
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		return
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			return
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return
		}

		msg := string(buf[:n])
		parts := strings.Split(msg, "\r\n")

		if len(parts) < 3 {
			continue
		}

		cmd := strings.ToUpper(parts[2])

		switch cmd {
		case "PING":
			conn.Write([]byte("+PONG\r\n"))
		case "ECHO":
			arg := parts[4]
			conn.Write([]byte("$" + fmt.Sprintf("%d", len(arg)) + "\r\n" + arg + "\r\n"))
		case "SET":
			key := parts[4]
			val := parts[6]
			e := entry{value: val}

			// check for PX argument
			if len(parts) >= 11 && strings.ToUpper(parts[8]) == "PX" {
				ms := parts[10]
				var msInt int
				fmt.Sscanf(ms, "%d", &msInt)
				e.expiresAt = time.Now().Add(time.Duration(msInt) * time.Millisecond)
				e.hasExpiry = true
			}

			mu.Lock()
			store[key] = e
			mu.Unlock()
			conn.Write([]byte("+OK\r\n"))
		case "GET":
			key := parts[4]
			mu.Lock()
			e, ok := store[key]
			if ok && e.hasExpiry && time.Now().After(e.expiresAt) {
				delete(store, key)
				ok = false
			}
			mu.Unlock()
			if ok {
				conn.Write([]byte("$" + fmt.Sprintf("%d", len(e.value)) + "\r\n" + e.value + "\r\n"))
			} else {
				conn.Write([]byte("$-1\r\n"))
			}
		}
	}
}