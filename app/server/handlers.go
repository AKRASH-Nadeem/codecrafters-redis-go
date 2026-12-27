package server

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type commandHandler func(c net.Conn, command string, args []resp.Value) error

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
		"LPUSH":  s.PushHandler,
		"RPUSH":  s.PushHandler,
		"LRANGE": s.LRangeHandler,
		"LLEN":   s.LLenHandler,
		"LPOP":   s.LPopHandler,
	}
	return s
}

func (s *Server) EchoHandler(c net.Conn, command string, args []resp.Value) error {
	RESPByte, err := args[0].Marshal()
	if err != nil {
		return err
	}
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) PingHandler(c net.Conn, command string, args []resp.Value) error {
	v := resp.Value{
		Typ: resp.SimpleString,
		Str: "PONG",
	}
	RESPByte, err := v.Marshal()
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) SetHandler(c net.Conn, command string, args []resp.Value) error {
	if len(args) < 2 || args[0].Null || args[1].Null {
		return errors.New("Invalid arguments")
	}
	entry := Entry{
		Type: TypeString,
	}
	var parse_time int64
	if len(args) > 2 {
		if len(args) < 4 {
			return errors.New("Invalid arguments")
		} else if args[2].Null || args[3].Null {
			return errors.New("Invalid arguments")
		} else if args[2].Typ != resp.BulkString {
			return errors.New("Invalid arguments")
		} else if time_unit := strings.ToUpper(args[2].String()); time_unit != "EX" && time_unit != "PX" {
			return errors.New("Invalid arguments")
		} else {
			var err error
			parse_time, err = strconv.ParseInt(args[3].String(), 10, 64)
			if err != nil {
				return errors.New("Invalid arguments")
			}
		}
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
	if args[1].Typ != resp.BulkString {
		return errors.New("UnSupported Value Type")
	}

	entry.Val = args[1].Bulk
	if parse_time > 0 {
		switch time_unit := strings.ToUpper(args[2].String()); time_unit {
		case "EX":
			entry.ExpiresAt = time.Now().Add(time.Duration(parse_time) * time.Second)
		case "PX":
			entry.ExpiresAt = time.Now().Add(time.Duration(parse_time) * time.Millisecond)
		}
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
func (s *Server) GetHandler(c net.Conn, command string, args []resp.Value) error {
	if len(args) < 1 || args[0].Null {
		return errors.New("Invalid arguments")
	}
	key := args[0].String()
	v := resp.Value{
		Typ: resp.BulkString,
	}
	value, exists := s.store.Get(key)
	if !exists {
		v.Null = true
		// return errors.New("Invalid Key")
	} else {
		bulkvalue, ok := value.Val.([]byte)
		if !ok {
			return errors.New("WRONGTYPE Operation against a key holding the wrong kind of value")
		}
		v.Bulk = bulkvalue
	}
	RESPByte, err := v.Marshal()
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) DeleteHandler(c net.Conn, command string, args []resp.Value) error {
	if len(args) < 1 {
		return errors.New("Invalid Arguments")
	}
	args_strings, err := resp.ToStrings(args)
	if err != nil {
		return err
	}
	n := s.store.Delete(args_strings...)

	v := resp.Value{
		Typ: resp.Integer,
		Num: int64(n),
	}
	RESPByte, err := v.Marshal()
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) PushHandler(c net.Conn, command string, args []resp.Value) error {
	if len(args) < 2 {
		return fmt.Errorf("Invalid Arguments")
	}
	if args[0].Null {
		return fmt.Errorf("Invalid Argument")
	}
	key := args[0].String()
	argsbytes, err := resp.ToBulkStringBytes(args[1:])
	if err != nil {
		return err
	}
	var PCount int
	var PErr error
	switch command {
	case "LPUSH":
		PCount, PErr = s.store.Push(key, argsbytes, true, false)
	case "RPUSH":
		PCount, PErr = s.store.Push(key, argsbytes, false, false)
	default:
		return fmt.Errorf("Invalid Argument")
	}
	if PErr != nil {
		return PErr
	}

	RESPValue := resp.Value{
		Typ: resp.Integer,
		Num: int64(PCount),
	}
	RESPByte, err := RESPValue.Marshal()
	if err != nil {
		return err
	}
	_, err = c.Write(RESPByte)
	return err
}

func (s *Server) LRangeHandler(c net.Conn, command string, args []resp.Value) error {
	if len(args) < 3 {
		return fmt.Errorf("Invalid Arguments")
	}
	key := args[0]
	start := args[1]
	stop := args[2]
	if (key.Null || key.Typ != resp.BulkString) || (start.Null || start.Typ != resp.BulkString) || (stop.Null || stop.Typ != resp.BulkString) {
		return fmt.Errorf("Invalid Arguments")
	}
	IntStart, star_ok := strconv.ParseInt(start.String(), 10, 64)
	IntStop, sto_ok := strconv.ParseInt(stop.String(), 10, 64)
	if star_ok != nil || sto_ok != nil {
		return fmt.Errorf("Invalid Arguments")
	}
	results, err := s.store.LRange(key.String(), int(IntStart), int(IntStop))
	if err != nil {
		return err
	}
	results_val, err := resp.ToBulkStringArray(results)
	if err != nil {
		return err
	}
	RESPVal := resp.Value{
		Typ:   resp.Array,
		Array: results_val,
	}
	RESPBytes, err := RESPVal.Marshal()
	if err != nil {
		return err
	}
	_, err = c.Write(RESPBytes)
	return err
}

func (s *Server) LLenHandler(c net.Conn, command string, args []resp.Value) error {
	if len(args) != 1 {
		return fmt.Errorf("Invalid Arguments")
	} else if args[0].Typ != resp.BulkString {
		return fmt.Errorf("Invalid Arguments")
	}

	length, error := s.store.LLen(args[0].String())
	if error != nil {
		return error
	}

	RESPVal := resp.Value{
		Typ: resp.Integer,
		Num: int64(length),
	}
	RESPByte, err := RESPVal.Marshal()
	if err != nil {
		return err
	}

	_, err = c.Write(RESPByte)
	return err

}

func (s *Server) LPopHandler(c net.Conn, command string, args []resp.Value) error {
	var array [][]byte
	var err error
	var RESPVal resp.Value
	switch len(args) {
	case 1:
		if args[0].Typ != resp.BulkString || args[0].Null {
			return fmt.Errorf("Invalid Arguments")
		}
		key := args[0].String()
		array, err = s.store.LPop(key, 1)
		if err != nil {
			return err
		}
		if len(array) < 1 {
			RESPVal = resp.Value{
				Typ:  resp.BulkString,
				Null: true,
			}
		} else {
			RESPVal = resp.Value{
				Typ:  resp.BulkString,
				Bulk: array[0],
			}
		}
	case 2:
		var num int
		var numErr error
		if args[1].Typ != resp.BulkString || args[1].Null {
			return fmt.Errorf("Invalid Arguments")
		} else if num, numErr = strconv.Atoi(args[1].String()); numErr != nil {
			return fmt.Errorf("Invalid Arguments")
		}
		key := args[0].String()
		array, err = s.store.LPop(key, num)
		if err != nil {
			return err
		}
		val_array, arrErr := resp.ToBulkStringArray(array)
		if arrErr != nil {
			return arrErr
		}
		RESPVal = resp.Value{
			Typ:   resp.Array,
			Array: val_array,
		}
	default:
		return fmt.Errorf("Invalid Arguments")
	}

	RESPByte, byteErr := RESPVal.Marshal()
	if byteErr != nil {
		return byteErr
	}
	_, err = c.Write(RESPByte)
	return err
}
