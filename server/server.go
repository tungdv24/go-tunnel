package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

const (
	authExpected = "secret-auth-key"
	tunnelDial   = "localhost:6000"
)

var (
	agentConn net.Conn
	mu        sync.Mutex
)

func main() {
	ln, err := net.Listen("tcp", ":0") // system chooses random port
	if err != nil {
		panic(err)
	}

	addr := ln.Addr().(*net.TCPAddr)
	port := addr.Port
	fmt.Fprintf(os.Stdout, "🔐 SSH server listening on random port: %d\n", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}
		go handleInitialConnection(conn)
	}
}

func handleInitialConnection(c net.Conn) {
	buf := make([]byte, 6)
	n, _ := c.Read(buf)
	header := string(buf[:n])

	switch {
	case header == "AUTH::":
		handleAgent(c)
	default:
		handleClient(c)
	}
}

func handleAgent(conn net.Conn) {
	buf := make([]byte, 128)
	n, _ := conn.Read(buf)
	token := string(buf[:n])
	if token != authExpected {
		fmt.Println("❌ Invalid agent auth")
		conn.Close()
		return
	}

	mu.Lock()
	agentConn = conn
	mu.Unlock()

	fmt.Println("✅ Agent connected")
	buf = make([]byte, 1)
	for {
		_, err := conn.Read(buf)
		if err != nil {
			fmt.Println("Agent disconnected")
			mu.Lock()
			agentConn = nil
			mu.Unlock()
			return
		}
	}
}

func handleClient(client net.Conn) {
	defer client.Close()

	mu.Lock()
	ac := agentConn
	mu.Unlock()

	if ac == nil {
		fmt.Println("⚠️ No agent connected")
		return
	}

	_, err := ac.Write([]byte("NEW\n"))
	if err != nil {
		fmt.Println("Failed to signal agent:", err)
		return
	}

	tunnel, err := net.Dial("tcp", tunnelDial)
	if err != nil {
		fmt.Println("Tunnel error:", err)
		return
	}
	defer tunnel.Close()

	fmt.Println("🔁 Forwarding SSH connection")

	go io.Copy(tunnel, client)
	io.Copy(client, tunnel)
}
