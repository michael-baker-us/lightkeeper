package transport

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"time"

	"lightkeeper/internal/model"
	"lightkeeper/internal/service"
)

// Offline means no connection was made. Once connected, failure might mean a
// request was applied, so clients must never restart and replay that request.
var Offline = model.Err("unavailable", "Lightkeeper service unavailable. Refresh before retrying.")

func Call(dir string, q model.Request, out any) *model.Fault {
	if service.Private(dir, os.ModeDir, 0700) != nil || service.Private(SocketPath(dir), os.ModeSocket, 0600) != nil {
		return Offline
	}
	c, e := net.DialTimeout("unix", SocketPath(dir), time.Second)
	if e != nil {
		return Offline
	}
	defer c.Close()
	offline := model.Err("unavailable", "Lost connection to Lightkeeper. Refresh before retrying.")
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
	if json.Unmarshal(line, &res) != nil || res.ID != q.ID {
		return offline
	}
	if res.V != 1 {
		return model.Err("unavailable", "Incompatible service protocol · expected v1")
	}
	if res.Error != nil {
		return res.Error
	}
	if !res.OK || json.Unmarshal(res.Result, out) != nil {
		return offline
	}
	return nil
}
