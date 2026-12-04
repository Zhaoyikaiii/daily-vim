package assistant

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const endpointFile = ".mcp-session.json"

type endpoint struct {
	Address   string `json:"address"`
	Token     string `json:"token"`
	SessionID string `json:"session_id"`
}

type call struct {
	Operation string          `json:"operation"`
	Arguments json.RawMessage `json:"arguments"`
}

type response struct {
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

type Request struct {
	Context context.Context
	call
	response chan response
}

func (r *Request) Respond(value any, err error) {
	result := response{Result: value}
	if err != nil {
		result = response{Error: err.Error()}
	}
	r.response <- result
}

type Bridge struct {
	server   *http.Server
	path     string
	endpoint endpoint
	requests chan *Request
	done     chan struct{}
	served   chan error
}

// Listen 只绑定本机回环地址，凭据文件仅当前用户可读。
func Listen(root, sessionID string) (*Bridge, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	b := &Bridge{
		path: filepath.Join(root, endpointFile), endpoint: endpoint{listener.Addr().String(), rand.Text(), sessionID},
		requests: make(chan *Request), done: make(chan struct{}), served: make(chan error, 1),
	}
	data, err := json.Marshal(b.endpoint)
	if err != nil {
		listener.Close()
		return nil, err
	}
	file, err := os.CreateTemp(root, ".mcp-session-*")
	if err != nil {
		listener.Close()
		return nil, err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), b.path)
	}
	if err != nil {
		listener.Close()
		return nil, err
	}
	b.server = &http.Server{Handler: http.HandlerFunc(b.handle), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		err := b.server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		b.served <- err
	}()
	return b, nil
}

func (b *Bridge) Close() error {
	close(b.done)
	return errors.Join(b.server.Close(), <-b.served, os.Remove(b.path))
}

func (b *Bridge) Next() *Request {
	select {
	case request := <-b.requests:
		return request
	case <-b.done:
		return nil
	}
}

func (b *Bridge) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/call" {
		http.NotFound(w, r)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+b.endpoint.Token)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var input call
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	request := &Request{Context: r.Context(), call: input, response: make(chan response, 1)}
	select {
	case b.requests <- request:
	case <-r.Context().Done():
		return
	case <-b.done:
		http.Error(w, "trainer closed", http.StatusServiceUnavailable)
		return
	}
	select {
	case result := <-request.response:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	case <-r.Context().Done():
	case <-b.done:
		http.Error(w, "trainer closed", http.StatusServiceUnavailable)
	}
}

type Client struct {
	root string
	http *http.Client
}

func NewClient(root string) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	return &Client{root: root, http: &http.Client{Transport: transport, Timeout: 40 * time.Second}}
}

// Call 每次读取当前会话的地址，训练器重启后仍可继续使用同一 MCP 进程。
func (c *Client) Call(ctx context.Context, operation string, input, output any) error {
	data, err := os.ReadFile(filepath.Join(c.root, endpointFile))
	if err != nil {
		return fmt.Errorf("cannot reach Daily Vim; start the trainer with the same -dir first: %w", err)
	}
	var target endpoint
	if err := json.Unmarshal(data, &target); err != nil {
		return err
	}
	host, _, err := net.SplitHostPort(target.Address)
	if err != nil || host != "127.0.0.1" || target.Token == "" {
		return errors.New("invalid local trainer endpoint; restart Daily Vim")
	}
	args, err := json.Marshal(input)
	if err != nil {
		return err
	}
	data, err = json.Marshal(call{operation, args})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+target.Address+"/call", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+target.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach Daily Vim; restart the trainer if it was closed: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("trainer returned HTTP %d", res.StatusCode)
	}
	var result struct {
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return err
	}
	if result.Error != "" {
		return errors.New(result.Error)
	}
	return json.Unmarshal(result.Result, output)
}
