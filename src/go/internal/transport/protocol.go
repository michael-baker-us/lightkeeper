package transport

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"time"
	"unicode/utf8"

	"lightkeeper/internal/model"
)

const maxFrame = 1 << 20

func decode(line []byte) (model.Request, *model.Fault) {
	var q model.Request
	invalid := model.Err("invalid_request", "Invalid request fields")
	if !utf8.Valid(line) || !json.Valid(line) || json.Unmarshal(line, &q) != nil {
		return q, invalid
	}
	if q.V != 1 {
		return q, model.Err("unsupported_version", "Expected v1")
	}
	if q.ID == "" || len(q.ID) > 128 || model.Clean(q.ID) != q.ID {
		return q, invalid
	}
	required := "v id op"
	switch q.Op {
	case "list":
	case "subscribe":
		if q.Visible != nil {
			required += " visible"
		}
	case "inspect":
		required += " target"
	case "stop", "release":
		required += " target ifRevision"
	case "lease":
		required += " target ifRevision durationSeconds"
	case "at":
		required += " target ifRevision deadline zone"
	default:
		return q, invalid
	}
	fields := map[string]bool{}
	for _, key := range strings.Fields(required) {
		fields[key] = true
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.Token()
	for dec.More() {
		k, err := dec.Token()
		key, ok := k.(string)
		if !ok || !fields[key] || err != nil {
			return q, invalid
		}
		delete(fields, key)
		v, err := dec.Token()
		if err != nil || v == nil {
			return q, invalid
		}
	}
	if len(fields) > 0 {
		return q, invalid
	}
	return q, nil
}

type response struct {
	V      int          `json:"v"`
	ID     string       `json:"id,omitempty"`
	OK     bool         `json:"ok"`
	Event  string       `json:"event,omitempty"`
	Result any          `json:"result,omitempty"`
	Error  *model.Fault `json:"error,omitempty"`
}

func send(c net.Conn, v any) error {
	b, e := json.Marshal(v)
	if e != nil || len(b) >= maxFrame {
		return errors.New("invalid frame")
	}
	c.SetWriteDeadline(time.Now().Add(3 * time.Second))
	_, err := c.Write(append(b, '\n'))
	return err
}

// Grow only when the snapshot is larger than the normal 4 KiB buffer.
func frame(reader *bufio.Reader) ([]byte, error) {
	var data []byte
	for {
		part, err := reader.ReadSlice('\n')
		if len(data)+len(part) > maxFrame {
			return nil, io.ErrShortBuffer
		}
		if len(data) == 0 && err == nil {
			return part, nil
		}
		data = append(data, part...)
		if err != bufio.ErrBufferFull {
			return data, err
		}
	}
}
