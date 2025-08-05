package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

const (
	authToken     = "secret-auth-key"
	tunnelPort    = ":6000"
)

var sshPortsToTry = []int{22, 2112, 2200}

func detectLocalSSH() string {
	for _, port := range sshPortsToTry {
		address := fmt.Sprintf("127.0.0.1:%d", port)
		conn, err := net.DialTimeout("tcp", address, 1*time.Second)
		if err == nil {
			conn.Close()
			fmt.Printf("✅ Detected SSH server on %s\n", address)
			return address
		}
	}
	fmt.Println("❌ No local SSH port found in common list. Falling back to 127.0.0.1:22")
	return "127.0.0.1:22"
}

func main() {
	serverIP := flag.String("server-ip", "", "Public server IP")
	serverPort := flag.String("server-port", "", "Public server SSH port")
	flag.Parse()

	if *serverIP == "" || *serverPort == "" {
		fmt.Println("Usage: ./agent --server-ip <IP> --server-port <PORT>")
		os.Exit(1)
	}

	publicServerAddr := *serverIP + ":" + *serverPort
	localSSH := detectLocalSSH()

	conn, err := net.Dial("tcp", publicServerAddr)
	if err != nil {
		fmt.Println("❌ Failed to connect to server:", err)
		os.Exit(1)
	}

	fmt.Println("🔌 Connected to", publicServerAddr)

	// Handshake
	conn.Write([]byte("AUTH::"))
	conn.Write([]byte(authToken))

	go listenForTunnelRequests(localSSH)

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("💥 Server disconnected:", err)
			return
		}
		if line == "NEW\n" {
			go openTunnel(localSSH)
		}
	}
}

func listenForTunnelRequests(localSSH string) {
	ln, err := net.Listen("tcp", tunnelPort)
	if err != nil {
		panic("Tunnel listen error: " + err.Error())
	}
	fmt.Println("🚪 Listening for tunnel on", tunnelPort)
}

func openTunnel(localSSH string) {
	conn, err := net.Listen("tcp", tunnelPort)
	if err != nil {
		fmt.Println("Error opening tunnel port:", err)
		return
	}
	client, err := conn.Accept()
	if err != nil {
		conn.Close()
		return
	}
	defer client.Close()
	conn.Close()

	ssh, err := net.Dial("tcp", localSSH)
	if err != nil {
		fmt.Printf("❌ Could not connect to SSH at %s: %v\n", localSSH, err)
		return
	}
	defer ssh.Close()

	fmt.Println("🔄 Forwarding SSH traffic")

	go io.Copy(ssh, client)
	io.Copy(client, ssh)
}
