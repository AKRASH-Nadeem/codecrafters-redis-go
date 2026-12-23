package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

const host = "127.0.0.1"
const port = "6379"

func handleConnection(con net.Conn, wg *sync.WaitGroup) error {
	defer con.Close()
	defer wg.Done()
	remote_con := con.RemoteAddr().String()
	fmt.Println("Connection received...", remote_con)
	data := make([]byte, 4096)
	for {
		// _ = con.SetReadDeadline(time.Now().Add(30 * time.Second))
		n, err := con.Read(data)
		if n > 0 {
			fmt.Print(remote_con, "> ", string(data[:n]))
			con.Write([]byte("+PONG\r\n"))
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return err
			}
			break
		}
	}
	return nil
}

func main() {
	var wg sync.WaitGroup
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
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
		wg.Add(1)
		go handleConnection(con, &wg)
	}

}
