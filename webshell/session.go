package webshell

import (
	"fmt"
	"net/http"
	"time"
)

const defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36 Edg/136.0.0.0"

const webshellUserTokenAPI = "https://linkcloud-admin.qiniu.io/api/proxy/jarvis/v1/webshell/usertoken"

// Options configures command execution timing.
type Options struct {
	IdleMS           int
	ConnectTimeoutMS int
	SendDelayMS      int
	Rows             int
	Cols             int
}

func defaultOptions() Options {
	return Options{
		IdleMS:           1200,
		ConnectTimeoutMS: 10000,
		SendDelayMS:      300,
		Rows:             24,
		Cols:             80,
	}
}

func mergeOptions(opts *Options) Options {
	merged := defaultOptions()
	if opts == nil {
		return merged
	}
	if opts.IdleMS > 0 {
		merged.IdleMS = opts.IdleMS
	}
	if opts.ConnectTimeoutMS > 0 {
		merged.ConnectTimeoutMS = opts.ConnectTimeoutMS
	}
	if opts.SendDelayMS > 0 {
		merged.SendDelayMS = opts.SendDelayMS
	}
	if opts.Rows > 0 {
		merged.Rows = opts.Rows
	}
	if opts.Cols > 0 {
		merged.Cols = opts.Cols
	}
	return merged
}

// Output is the result of a command execution.
type Output struct {
	Command     string
	RawOutput   string
	CleanOutput string
}

// AsyncResult is returned from RunAsync.
type AsyncResult struct {
	Output *Output
	Err    error
}

// Session is a webshell session bound to a node.
type Session struct {
	nodeID    string
	userToken string
	opts      Options
}

// NewSession creates a webshell session.
// token is the NiuLink admin authorization token; the webshell user token is resolved once here.
func NewSession(nodeID, token string, opts *Options) (*Session, error) {
	// userToken, err := fetchWebshellUserToken(nodeID, token)
	// if err != nil {
	// 	return nil, err
	// }
	return &Session{
		nodeID:    nodeID,
		userToken: token,
		opts:      mergeOptions(opts),
	}, nil
}

// Run executes a command synchronously and returns output.
func (s *Session) Run(command string) (*Output, error) {
	raw, err := executeCommand(s.nodeID, s.userToken, command, s.opts)
	if err != nil {
		return nil, err
	}
	return &Output{
		Command:     command,
		RawOutput:   raw,
		CleanOutput: stripANSI(raw),
	}, nil
}

// RunAsync executes a command asynchronously.
func (s *Session) RunAsync(command string) <-chan AsyncResult {
	ch := make(chan AsyncResult, 1)
	go func() {
		out, err := s.Run(command)
		ch <- AsyncResult{Output: out, Err: err}
		close(ch)
	}()
	return ch
}

func fetchWebshellUserToken(nodeID, authToken string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, webshellUserTokenAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Authorization", authToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	req.Header.Set("Origin", "https://linkcloud-admin.qiniu.io")
	req.Header.Set("Referer", AdminWebshellPage(nodeID))
	req.Header.Set("User-Agent", defaultUserAgent)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("fetch usertoken: HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(resp.Body, &payload); err != nil {
		return "", err
	}
	if payload.Token == "" {
		return "", fmt.Errorf("webshell usertoken 接口没有返回 token")
	}
	return payload.Token, nil
}
