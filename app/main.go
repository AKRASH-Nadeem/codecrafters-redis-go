package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/server"
)

const host = "127.0.0.1"

// const port = "1234"

const port = "6379"

var RedisStore *server.Store = server.NewStore()
var Server *server.Server = server.NewServer(RedisStore)

func commandDispatcher(v resp.Value, c net.Conn) error {
	var command string
	args := make([]resp.Value, 0)
	switch v.Typ {
	case resp.SimpleString:
		command = v.Str
		args = append(args, resp.Value{})
	case resp.Array:
		command = v.Array[0].String()
		args = append(args, v.Array[1:]...)
	}
	handler, ok := Server.Handlers[strings.ToUpper(command)]
	if !ok {
		_, err := c.Write([]byte("-ERR unkown Command '" + command + "'\r\n"))
		return err
	}
	return handler(c, strings.ToUpper(command), args)
}

func handleConnection(con net.Conn) error {
	defer con.Close()
	remote_con := con.RemoteAddr().String()
	fmt.Println("Connection received...", remote_con)
	Reader := bufio.NewReader(con)
	for {
		// _ = con.SetReadDeadline(time.Now().Add(30 * time.Second))
		RESPValue, err := resp.ReadRESP(Reader)
		if err != nil {
			if errors.Is(err, resp.ErrUnexpectedRESPType) {
				fmt.Println(err.Error())
				_, _ = Reader.Discard(Reader.Buffered())
				response_ := resp.Value{
					Typ: resp.Error,
					Str: "unknown command",
				}
				response_bytes, err := response_.Marshal()
				if err != nil {
					fmt.Println("Err: ", err.Error())
					break
				}
				fmt.Println(string(response_bytes))
				con.Write(response_bytes)
				continue
			}
			if !errors.Is(err, io.EOF) {
				fmt.Println(err)
			}
			break
		}
		fmt.Println(con.RemoteAddr().String()+">", RESPValue)
		error := commandDispatcher(RESPValue, con)
		if error != nil {
			ErrorVal := resp.Value{
				Typ: resp.Error,
				Str: "(error) " + error.Error(),
			}
			ErrorByte, e := ErrorVal.Marshal()
			if e != nil {
				fmt.Println("Error Parsing : ", e.Error())
				break
			}

			if _, wErr := con.Write(ErrorByte); wErr != nil {
				fmt.Println("Error Sending Data : ", wErr.Error())
			}
		}
	}
	return nil
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	address := fmt.Sprintf("%s:%s", host, port)
	l, err := net.Listen("tcp", address)
	if err != nil {
		fmt.Println("Failed to bind to port ", address)
		os.Exit(1)
	}
	defer l.Close()
	for {
		con, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handleConnection(con)
	}
}
