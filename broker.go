package main

import (
	"bufio"
	"fmt"
	"net"
)

func readFromStream(stream_rw *bufio.ReadWriter) (*string, error) {
	var err error

	header, err := stream_rw.ReadByte()
	if err != nil {
		return nil, err
	}

	data, err := stream_rw.Peek(int(header))
	if err != nil {
		return nil, err
	}

	_, err = stream_rw.Discard(int(header))
	if err != nil {
		return nil, err
	}

	var data_str = string(data)
	return &data_str, err
}

func writeToStream(stream_rw *bufio.ReadWriter, data string) error {
	var err error

	err = stream_rw.WriteByte(byte(len(data)))
	if err != nil {
		return err
	}
	_, err = stream_rw.WriteString(data)
	if err != nil {
		return err
	}

	stream_rw.Flush()

	return nil
}

const BROKER_PORT = 10000

type Broker struct {
}

func (b *Broker) startBrokerServer() error {

	ln, _ := net.Listen("tcp", fmt.Sprintf(":%d", BROKER_PORT))
	for {
		conn, _ := ln.Accept()
		stream_rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))

		var err error
		data, err := readFromStream(stream_rw)
		if err != nil {
			return err
		}

		// Write it back
		err = writeToStream(stream_rw, *data)

		err = conn.Close()
		if err != nil {
			return err
		}
	}

}
