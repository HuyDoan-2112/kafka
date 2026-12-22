package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

func main() {
	fmt.Printf("Arguments: %v\n", os.Args)
	if os.Args[1] == "server" {
		spawnServer()
	} else {
		clientConnect(os.Args[2])
	}

}

func spawnServer() {
	var wg sync.WaitGroup
	wg.Go(func() { startServer("10001") })
	wg.Go(func() { startServer("10002") })
	wg.Wait()

}
func startServer(port string) {
	ln, _ := net.Listen("tcp", ":"+port)
	conn, _ := ln.Accept()
	stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))

	for {

		header, _ := stream_rw.ReadByte()

		data, _ := stream_rw.Peek(int(header))
		fmt.Printf("Received from the client: %s\n", data)
		if strings.Trim(string(data), "\n ") == "bye" {
			break
		}

		newData := fmt.Sprintf("Received from client: %s", string(data))
		stream_rw.Discard(int(header))
		time.Sleep(2000 * time.Millisecond)

		stream_rw.WriteByte(byte(len(newData)))
		stream_rw.WriteString(newData)
		stream_rw.Flush()

	}
	conn.Close()
}

func clientConnect(port string) {
	conn, _ := net.Dial("tcp", ":"+port)
	rd := bufio.NewReader(os.Stdin)
	stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))

	for {
		line, err := rd.ReadString('\n')
		if err != nil {
			return
		}
		fmt.Printf("Send to the server: %s\n", line)

		// write
		stream_rw.WriteByte(byte(len(line)))
		stream_rw.WriteString(line)
		stream_rw.Flush()

		header, err := stream_rw.ReadByte()
		if err != nil {
			return
		}
		data, _ := stream_rw.Peek(int(header))
		fmt.Printf("Received from the client: %s\n", string(data))
		stream_rw.Discard(int(header))
	}
}
