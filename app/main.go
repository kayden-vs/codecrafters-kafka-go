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

	for {

		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		// read the size of msg
		sizeBuf := make([]byte, 4)
		_, err = io.ReadFull(conn, sizeBuf)
		if err != nil {
			return
		}

		msgSize := binary.BigEndian.Uint32(sizeBuf)

		// Allocate space for the entire message, including size prefix
		buf := make([]byte, int(msgSize)+4)

		// Copy the already-read size prefix
		copy(buf[:4], sizeBuf)

		_, err = io.ReadFull(conn, buf[4:])
		if err != nil {
			fmt.Println("Error reading data:", err)
			return
		}

		corr_id := int32(binary.BigEndian.Uint32(buf[8:12]))
		req_api_version := int16(binary.BigEndian.Uint16(buf[6:8]))

		// TODO
		// // find the body offset
		// n := int16(binary.BigEndian.Uint16(buf[12:14])) // client id len
		//
		// body_offset := 14 + n +\

		var err_code int16
		if req_api_version > 4 || req_api_version < 0 {
			err_code = 35
		}

		msg := Message{
			Message_size: 0,
			Header: Header{
				correlation_id: corr_id,
				// req_api_version: req_api_version,
			},
			Body: Body{
				Error_code: err_code,
			},
		}

		response := msg.Byte()
		_, err = conn.Write(response)
		if err != nil {
			fmt.Println("Failed to write the response")
		}
	}
}

type Message struct {
	Message_size int32
	Header       Header
	Body         Body
}

func (m *Message) Byte() []byte {
	buf := make([]byte, 10)

	binary.BigEndian.PutUint32(buf[0:4], uint32(m.Message_size))

	// header
	// binary.BigEndian.PutUint16(buf[6:8], uint16(m.Header.req_api_version))
	binary.BigEndian.PutUint32(buf[4:8], uint32(m.Header.correlation_id))

	// body
	binary.BigEndian.PutUint16(buf[8:10], uint16(m.Body.Error_code))

	return buf
}

type Header struct {
	correlation_id  int32
	req_api_version int16
}

type Body struct {
	Error_code int16
}
