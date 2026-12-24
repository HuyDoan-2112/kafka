package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
)

type Producer struct {
}

func (p *Producer) registerWithBroker(port int16) error {
	var err error
	conn, _ := net.Dial("tcp", fmt.Sprintf(":%d", BROKER_PORT))
	// Read input from stdin and write to stream.
	stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	port_str := fmt.Sprintf("%d", port)
	message := Message{
		P_REG: &port_str,
	}
	err = writeMessageToStream(stream_rw, message)
	if err != nil {
		panic(err)
	}

	// Try to read back from the stream
	resp, err := readMessageFromStream(stream_rw)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Receive response from broker: %v\n", *resp.R_P_REG)
	return nil
}

func (p *Producer) startProducerServer(port int16) error {
	var err error
	// Listen before registering: the broker dials back to this port
	// as soon as it handles the registration.
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		panic(err)
	}

	err = p.registerWithBroker(port)
	if err != nil {
		panic(err)
	}

	conn, _ := ln.Accept()
	stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	rd := bufio.NewReader(os.Stdin)

	for {
		line, err := rd.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			} else {
				// probably panic here
			}
		}
		// Write ECHO
		err = writeMessageToStream(stream_rw, Message{
			ECHO: &line,
		})
		if err != nil {
			break
		}

		// Try to read back from the stream
		resp, err := readMessageFromStream(stream_rw)
		if err != nil {
			break
		}
		fmt.Printf("Receive message from broker: %s\n", *resp.R_ECHO)
	}
	err = conn.Close()
	if err != nil {
		return err
	}
	return nil
}
