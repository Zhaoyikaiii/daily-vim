package assistant

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLocalBridgeAuthenticatesRequestsAndCleansUp(t *testing.T) {
	c, _ := newCoach(t)
	root := t.TempDir()
	// 已有凭据文件的权限也必须在更新会话时收紧。
	if err := os.WriteFile(filepath.Join(root, endpointFile), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	b, err := Listen(root, c.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	ownerDone := make(chan struct{})
	go func() {
		defer close(ownerDone)
		for request := b.Next(); request != nil; request = b.Next() {
			value, err := c.Handle(request)
			request.Respond(value, err)
		}
	}()
	if info, err := os.Stat(b.path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatalf("凭据文件权限错误：%v, %v", info, err)
	}
	for _, tc := range []struct {
		name, method, path, token, body string
		want                            int
	}{
		{"缺少凭据", "POST", "/call", "", `{}`, http.StatusUnauthorized},
		{"错误凭据", "POST", "/call", "wrong", `{}`, http.StatusUnauthorized},
		{"错误方法", "GET", "/call", b.endpoint.Token, ``, http.StatusNotFound},
		{"错误路径", "POST", "/other", b.endpoint.Token, `{}`, http.StatusNotFound},
		{"无效输入", "POST", "/call", b.endpoint.Token, `{`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tc.method, "http://"+b.endpoint.Address+tc.path, strings.NewReader(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+tc.token)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			io.Copy(io.Discard, res.Body)
			if res.StatusCode != tc.want {
				t.Fatalf("HTTP %d, want %d", res.StatusCode, tc.want)
			}
		})
	}
	client := NewClient(root)
	var context Context
	if err := client.Call(t.Context(), "get_context", Target{}, &context); err != nil || context.SessionID != c.SessionID {
		t.Fatalf("真实桥接调用失败：%+v, %v", context, err)
	}
	if err := client.Call(t.Context(), "unknown", struct{}{}, &context); err == nil {
		t.Fatal("未知操作没有返回错误")
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	<-ownerDone
	if _, err := os.Stat(b.path); !os.IsNotExist(err) {
		t.Fatal("退出后仍保留了会话凭据", err)
	}
	if err := client.Call(t.Context(), "get_context", Target{}, &context); err == nil {
		t.Fatal("退出后的桥接调用未报告会话关闭")
	}
}

func TestBridgeCallCancellation(t *testing.T) {
	b, err := Listen(t.TempDir(), "session")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	client := NewClient(filepath.Dir(b.path))
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		var output Context
		done <- client.Call(ctx, "get_context", Target{}, &output)
	}()
	request := b.Next()
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("取消调用仍返回成功")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("取消后仍等待终端处理")
	}
	<-request.Context.Done()
}
