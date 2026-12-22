package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	fmt.Printf("Arguments: %v\n", os.Args)
	if os.Args[1] == "server" {
		startServer()
	} else {
		clientConnect()
	}

}

func startServer() {
	ln, _ := net.Listen("tcp", ":1234")
	conn, _ := ln.Accept()
	stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	header, _ := stream_rw.ReadByte()
	data, _ := stream_rw.Peek(int(header))
	fmt.Printf("Received from the client: %s\n", string(data))

	time.Sleep(2000 * time.Millisecond)

	stream_rw.Discard(int(header))
	stream_rw.WriteByte(header)
	stream_rw.WriteString(string(data))
	stream_rw.Flush()

	conn.Close()
}

func clientConnect() {
	conn, _ := net.Dial("tcp", ":1234")

	rd := bufio.NewReader(os.Stdin)
	line, err := rd.ReadString('\n')
	if err != nil {
		return
	}
	fmt.Printf("Send to the server: %s\n", line)

	stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))

	// write
	stream_rw.WriteByte(byte(len(line)))
	stream_rw.WriteString(line)
	stream_rw.Flush()

	header, _ := stream_rw.ReadByte()
	data, _ := stream_rw.Peek(int(header))
	fmt.Printf("Received from the client: %s\n", string(data))
	stream_rw.Discard(int(header))

	conn.Close()
}
