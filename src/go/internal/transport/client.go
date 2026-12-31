package transport

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"time"

	"portside/internal/model"
	"portside/internal/service"
)

func Call(dir string, q model.Request, out any) *model.Fault {
	offline := model.Err("unavailable", "Portside service unavailable. Refresh before retrying.")
	if service.Private(dir, os.ModeDir, 0700) != nil || service.Private(path(dir), os.ModeSocket, 0600) != nil {
		return offline
	}
	c, e := net.DialTimeout("unix", path(dir), time.Second)
	if e != nil {
		return offline
	}
	defer c.Close()
	if !peer(c.(*net.UnixConn)) || send(c, q) != nil {
		return offline
	}
	c.SetReadDeadline(time.Now().Add(8 * time.Second))
	line, e := frame(bufio.NewReader(c))
	if e != nil {
		return offline
	}
	var res struct {
		V      int
		ID     string
		OK     bool
		Result json.RawMessage
		Error  *model.Fault
	}
	if json.Unmarshal(line, &res) != nil || res.ID != q.ID || res.V != 1 {
		return offline
	}
	if res.Error != nil {
		return res.Error
	}
	if !res.OK || json.Unmarshal(res.Result, out) != nil {
		return offline
	}
	return nil
}
