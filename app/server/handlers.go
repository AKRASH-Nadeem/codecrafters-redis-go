package server

import (
	"errors"
	"net"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type commandHandler func(c net.Conn, args []resp.Value) error

type Server struct {
	store    *Store
	Handlers map[string]commandHandler
}

func NewServer(store *Store) *Server {
	s := &Server{store: store}
	s.Handlers = map[string]commandHandler{
		"ECHO":   s.EchoHandler,
		"PING":   s.PingHandler,
		"SET":    s.SetHandler,
		"GET":    s.GetHandler,
		"DELETE": s.DeleteHandler,
	}
	return s
}

func (s *Server) EchoHandler(c net.Conn, args []resp.Value) error {
	RESPByte, err := args[0].Marshal()
	if err != nil {
		return err
	}
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) PingHandler(c net.Conn, args []resp.Value) error {
	v := resp.Value{
		Typ: resp.SimpleString,
		Str: "PONG",
	}
	RESPByte, err := v.Marshal()
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) SetHandler(c net.Conn, args []resp.Value) error {
	if len(args) < 2 || args[0].Null || args[1].Null {
		return errors.New("Invalid Number of arguments")
	}
	var key string
	switch arg := args[0]; arg.Typ {
	case resp.SimpleString:
		key = arg.Str
	case resp.BulkString:
		key = arg.String()
	default:
		return errors.New("UnSupported Key Type")
	}
	if !(args[1].Typ == resp.BulkString) {
		return errors.New("UnSupported Value Type")
	}
	val := args[1].Bulk
	entry := Entry{
		Type: TypeString,
		Val:  val,
	}
	s.store.Set(key, entry)
	v := resp.Value{
		Typ: resp.SimpleString,
		Str: "OK",
	}
	RESPByte, err := v.Marshal()
	_, err = c.Write(RESPByte)
	return err
}
func (s *Server) GetHandler(c net.Conn, args []resp.Value) error {
	if len(args) < 1 || args[0].Null {
		return errors.New("Invalid Number of arguments")
	}
	key := args[0].String()
	value, exists := s.store.Get(key)
	if !exists {
		return errors.New("Invalid Key")
	}
	bulkvalue, ok := value.Val.([]byte)
	if !ok {
		return errors.New("WRONGTYPE Operation against a key holding the wrong kind of value")
	}
	v := resp.Value{
		Typ:  resp.BulkString,
		Bulk: bulkvalue,
	}
	RESPByte, err := v.Marshal()
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) DeleteHandler(c net.Conn, args []resp.Value) error {
	v := resp.Value{
		Typ: resp.SimpleString,
		Str: "PONG",
	}
	RESPByte, err := v.Marshal()
	_, err = c.Write(RESPByte)
	return err
}
