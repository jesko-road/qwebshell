package webshell

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

func decodeJSON(r io.Reader, out any) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func executeCommand(nodeID, userToken, command string, opts Options) (string, error) {
	wsURL := WebshellWSURL(nodeID, userToken)
	dialer := websocket.Dialer{
		HandshakeTimeout: time.Duration(opts.ConnectTimeoutMS) * time.Millisecond,
	}

	header := http.Header{}
	header.Set("Origin", "https://linkcloud-admin.qiniu.io")
	header.Set("User-Agent", defaultUserAgent)

	conn, _, err := dialer.Dial(wsURL, header)
	if err != nil {
		return "", fmt.Errorf("websocket 连接失败: %w", err)
	}
	defer conn.Close()

	messages := make([]string, 0)
	done := make(chan struct{})
	timedOut := false

	connectTimer := time.AfterFunc(time.Duration(opts.ConnectTimeoutMS)*time.Millisecond, func() {
		timedOut = true
		messages = append(messages, "连接超时")
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "timeout"))
	})
	defer connectTimer.Stop()

	var idleTimer *time.Timer
	scheduleClose := func() {
		if idleTimer != nil {
			idleTimer.Stop()
		}
		idleTimer = time.AfterFunc(time.Duration(opts.IdleMS)*time.Millisecond, func() {
			_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "done"))
		})
	}

	go func() {
		defer close(done)
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			messages = append(messages, string(data))
			scheduleClose()
		}
	}()

	connectTimer.Stop()

	sizeMsg := fmt.Sprintf("1%d-%d", opts.Rows, opts.Cols)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(sizeMsg)); err != nil {
		return "", err
	}

	time.Sleep(time.Duration(opts.SendDelayMS) * time.Millisecond)

	cmdMsg := fmt.Sprintf("0%s\r", command)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(cmdMsg)); err != nil {
		return "", err
	}
	scheduleClose()

	<-done
	if timedOut {
		return strings.Join(messages, ""), fmt.Errorf("websocket 连接超时")
	}
	return strings.Join(messages, ""), nil
}
