package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:9092")
	if err != nil {
		fmt.Println("Failed to bind to port 9092")
		os.Exit(1)
	}
	conn, err := l.Accept()
	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}

	buf := make([]byte, 12)

	_, err = io.ReadFull(conn, buf)
	if err != nil {
		fmt.Println("Error reading data:", err)
		return
	}

	corr_id := int32(binary.BigEndian.Uint32(buf[8:12]))

	msg := Message{Message_size: 0, Header: Header{correlation_id: corr_id}}
	response := msg.Byte()
	_, err = conn.Write(response)
	if err != nil {
		fmt.Println("Failed to write the response")
	}
}

type Message struct {
	Message_size int32
	Header       Header
	Body         Body
}

func (m *Message) Byte() []byte {
	buf := make([]byte, 12)

	binary.BigEndian.PutUint32(buf[0:4], uint32(m.Message_size))
	binary.BigEndian.PutUint32(buf[4:8], uint32(m.Header.correlation_id))

	return buf
}

type Header struct {
	correlation_id int32
}

type Body struct {
}
