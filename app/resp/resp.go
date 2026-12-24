package resp

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	SimpleString = '+'
	Error        = '-'
	Integer      = ':'
	BulkString   = '$'
	Array        = '*'
)

var ErrUnexpectedRESPType = errors.New("unexpected RESP type")

type Value struct {
	Typ   byte
	Str   string
	Num   int64
	Bulk  []byte
	Array []Value
	Null  bool
}

func (v Value) String() string {
	if v.Null {
		return "(nil)"
	}

	switch v.Typ {
	case SimpleString:
		return v.Str
	case Error:
		return "(error) " + v.Str
	case Integer:
		return strconv.FormatInt(v.Num, 10)
	case BulkString:
		return string(v.Bulk)
	case Array:
		items := make([]string, len(v.Array))
		for i, item := range v.Array {
			items[i] = item.String() // Recursively formats nested arrays
		}
		return strings.Join(items, " ")
	default:
		return fmt.Sprintf("unknown RESP type: %q", v.Typ)
	}
}

func ToStrings(values []Value) ([]string, error) {
	res := make([]string, len(values))
	for i, item := range values {
		switch item.Typ {
		case BulkString:
			if item.Null {
				return nil, fmt.Errorf("ERR Protocol error: invalid bulk length")
			}
			res[i] = string(item.Bulk)
		case SimpleString:
			res[i] = item.Str
		default:
			return nil, fmt.Errorf("ERR invalid argument type: %v", item.Typ)
		}
	}
	return res, nil
}

func ToBulkStringBytes(values []Value) ([][]byte, error) {
	res := make([][]byte, len(values))
	for i, item := range values {
		switch item.Typ {
		case BulkString:
			if item.Null {
				return nil, fmt.Errorf("ERR Protocol error: invalid bulk length")
			}
			res[i] = item.Bulk
		case SimpleString:
			res[i] = []byte(item.Str)
		default:
			return nil, fmt.Errorf("ERR invalid argument type: %v", item.Typ)
		}
	}
	return res, nil
}
func ToBulkStringArray(values [][]byte) ([]Value, error) {
	res := make([]Value, len(values))
	for i, item := range values {
		res[i] = Value{
			Typ:  BulkString,
			Bulk: item,
		}
	}
	return res, nil
}

func (v *Value) Marshal() ([]byte, error) {
	switch v.Typ {
	case SimpleString:
		// Format: "+OK\r\n"
		return v.marshalSimple(SimpleString, v.Str), nil
	case Error:
		// Format: "-ERR something went wrong\r\n"
		return v.marshalSimple(Error, "ERR "+v.Str), nil
	case Integer:
		// Format: ":42\r\n"
		buf := make([]byte, 0, 24)
		buf = append(buf, Integer)
		buf = strconv.AppendInt(buf, v.Num, 10)
		buf = append(buf, '\r', '\n')
		return buf, nil
	case BulkString:
		// Format for Null: "$-1\r\n"
		if v.Null {
			return []byte("$-1\r\n"), nil
		}
		// Format: "$<len>\r\n<bytes>\r\n"
		var b []byte
		b = append(b, BulkString)
		b = strconv.AppendInt(b, int64(len(v.Bulk)), 10)
		b = append(b, '\r', '\n')
		b = append(b, v.Bulk...)
		b = append(b, '\r', '\n')
		return b, nil
	case Array:
		// Format for Null: "*-1\r\n"
		if v.Null {
			return []byte("*-1\r\n"), nil
		}
		// Format: "*<count>\r\n<element1><element2>..."
		var b []byte
		b = append(b, Array)
		b = strconv.AppendInt(b, int64(len(v.Array)), 10)
		b = append(b, '\r', '\n')

		for _, elem := range v.Array {
			elemByte, err := elem.Marshal()
			if err != nil {
				return nil, err
			}
			b = append(b, elemByte...)
		}
		return b, nil
	default:
		return nil, errors.New("cannot marshal unknown RESP type")
	}
}

func (v *Value) marshalSimple(prefix byte, s string) []byte {
	b := make([]byte, 0, len(s)+3)
	b = append(b, prefix)
	b = append(b, s...)
	b = append(b, '\r', '\n')
	return b
}

func readLine(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	if !bytes.HasSuffix(line, []byte("\r\n")) {
		return nil, errors.New("invalid RESP line ending")
	}
	return line[:len(line)-2], nil
}

func ReadRESP(reader *bufio.Reader) (Value, error) {
	prefixByte, err := reader.ReadByte()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return Value{}, err
		}
		fmt.Println("Error: ", err.Error())
		return Value{}, err
	}

	switch prefixByte {
	case SimpleString, Error:
		line, err := readLine(reader)
		return Value{
			Typ: prefixByte,
			Str: string(line),
		}, err
	case Integer:
		line, err := readLine(reader)
		if err != nil {
			return Value{}, err
		}
		n, err := strconv.ParseInt(string(line), 10, 64)
		return Value{
			Typ: prefixByte,
			Num: n,
		}, nil
	case BulkString:
		line, err := readLine(reader)
		if err != nil {
			return Value{}, err
		}

		n, err := strconv.Atoi(string(line))
		if err != nil {
			return Value{}, err
		}
		if n == -1 {
			return Value{Typ: prefixByte, Null: true}, nil
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(reader, buf); err != nil {
			return Value{}, err
		}
		return Value{
			Typ:  prefixByte,
			Bulk: buf[:n],
		}, nil
	case Array:
		line, err := readLine(reader)
		if err != nil {
			return Value{}, nil
		}
		count, err := strconv.Atoi(string(line))
		if err != nil {
			return Value{}, err
		}
		if count == -1 {
			return Value{
				Typ:  prefixByte,
				Null: true,
			}, nil
		}
		items := make([]Value, 0, count)
		for i := 0; i < count; i++ {
			v, err := ReadRESP(reader)
			if err != nil {
				return Value{}, err
			}
			items = append(items, v)
		}
		return Value{
			Typ:   prefixByte,
			Array: items,
		}, nil
	default:
		reader.Discard(reader.Buffered())
		return Value{
			Null: true,
		}, fmt.Errorf("(case default) %w: %s", ErrUnexpectedRESPType, string(prefixByte))
	}
}
