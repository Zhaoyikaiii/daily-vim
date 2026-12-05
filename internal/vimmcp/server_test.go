package vimmcp

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"testing"
	"time"

	"daily-vim/internal/assistant"
	"daily-vim/internal/catalog"
	"daily-vim/internal/i18n"
	"daily-vim/internal/training"
	"daily-vim/internal/zedkeys"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connectMCP(t *testing.T, root string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	serverIn, clientOut := io.Pipe()
	clientIn, serverOut := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, root, serverIn, serverOut) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "daily-vim-integration", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.IOTransport{Reader: clientIn, Writer: clientOut}, nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		session.Close()
		cancel()
		serverOut.Close()
		select {
		case err := <-done:
			if err != nil && err != context.Canceled {
				t.Error("MCP 关闭失败", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("MCP 未在连接关闭后退出")
		}
	})
	return session
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, args any, output any) {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "daily_vim_" + name, Arguments: args})
	if err != nil || result.IsError {
		t.Fatalf("调用 %s 失败：%+v, %v", name, result, err)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err == nil {
		err = json.Unmarshal(data, output)
	}
	if err != nil {
		t.Fatal("无效结构化输出", err)
	}
}

func TestMCPToolsUseTheLiveSessionOverStdio(t *testing.T) {
	root := t.TempDir()
	lang, err := i18n.Load("zh")
	if err != nil {
		t.Fatal(err)
	}
	lessons, err := catalog.Load("zh")
	if err != nil {
		t.Fatal(err)
	}
	trainingSession, err := training.New(root, lessons[:3], func(string, int, int, i18n.Bundle) error { return nil }, lang)
	if err != nil {
		t.Fatal(err)
	}
	if err := trainingSession.Open(0); err != nil {
		t.Fatal(err)
	}
	coach := assistant.New(trainingSession, zedkeys.LoadUser())
	question, err := coach.Ask("这里为什么按 x？")
	if err != nil {
		t.Fatal(err)
	}
	bridge, err := assistant.Listen(root, coach.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	ownerDone := make(chan struct{})
	go func() {
		defer close(ownerDone)
		for request := bridge.Next(); request != nil; request = bridge.Next() {
			value, err := coach.Handle(request)
			request.Respond(value, err)
		}
	}()
	t.Cleanup(func() {
		bridge.Close()
		<-ownerDone
		trainingSession.Close()
	})
	session := connectMCP(t, root)
	tools, err := session.ListTools(t.Context(), nil)
	if err != nil || len(tools.Tools) != 7 {
		t.Fatalf("MCP 工具发现失败：%+v, %v", tools, err)
	}
	for _, tool := range tools.Tools {
		if tool.InputSchema == nil || tool.OutputSchema == nil || tool.Annotations == nil {
			t.Fatalf("工具缺少输入输出或行为说明：%+v", tool)
		}
	}
	var original assistant.Context
	callTool(t, session, "get_context", assistant.Target{}, &original)
	if original.RequestID != question.ID || original.Language != "zh" || !original.SavedOnly || original.Revision == "" {
		t.Fatal("未读取到当前终端问题", original)
	}
	var hint assistant.HintResult
	callTool(t, session, "get_hint", assistant.HintInput{Target: assistant.Target{RequestID: question.ID}, Level: 3}, &hint)
	if hint.Text == "" || hint.Level != 3 {
		t.Fatal("缺少完整提示", hint)
	}
	if err := os.WriteFile(original.Answer.Path, []byte(lessons[0].Goal), 0600); err != nil {
		t.Fatal(err)
	}
	var current assistant.Context
	callTool(t, session, "get_context", assistant.Target{LessonID: 1}, &current)
	input := assistant.CheckInput{Target: assistant.Target{SessionID: coach.SessionID, LessonID: 1}, Revision: current.Revision}
	var check assistant.CheckResult
	callTool(t, session, "check_answer", input, &check)
	var progress assistant.Progress
	callTool(t, session, "get_progress", struct{}{}, &progress)
	if !check.Passed || progress.Completed != 0 || progress.CurrentLessonID != 1 {
		t.Fatal("只读工具推进了进度", check, progress)
	}
	var submission assistant.Submission
	callTool(t, session, "submit_attempt", input, &submission)
	if !submission.Advanced || submission.CurrentLessonID != 2 {
		t.Fatal("提交没有更新正在运行的会话", submission)
	}
	var receipt assistant.Receipt
	callTool(t, session, "reply", assistant.ReplyInput{SessionID: coach.SessionID, RequestID: original.RequestID, Revision: original.Revision, Text: "按 Esc，再按 x 删除光标处的字符。"}, &receipt)
	if receipt.Status != "delivered" || !receipt.Stale {
		t.Fatal("延迟回复没有标明原题和旧内容", receipt)
	}
	extension := catalog.Extension{Key: "mcp-uppercase-word", Start: "package practice\nconst mode = \"ready\"\n", Goal: "package practice\nconst mode = \"READY\"\n", Line: 2, Column: 15, Keys: "gUiw",
		EN: catalog.LessonText{Title: "Uppercase a word", Topic: "g commands", Task: "Change ready to READY.", Technique: "Use gUiw.", Hint: "The cursor is on ready."},
		ZH: catalog.LessonText{Title: "转换整个词", Topic: "g 命令", Task: "把 ready 改成 READY。", Technique: "用 gUiw 转成大写。", Hint: "光标在 ready 上。"}}
	var added assistant.AddLessonsResult
	addition := assistant.AddLessonsInput{SessionID: coach.SessionID, Lessons: []catalog.Extension{extension}}
	callTool(t, session, "add_lessons", addition, &added)
	if added.Added != 1 || added.Total != 4 || added.CurrentLessonID != 2 || added.Lessons[0].LessonID != 4 {
		t.Fatal("新增练习未进入当前会话或改变了当前题", added)
	}
	callTool(t, session, "add_lessons", addition, &added)
	if added.Added != 0 || added.Total != 4 || added.Lessons[0].Created {
		t.Fatal("重试新增练习产生了重复题目", added)
	}
	callTool(t, session, "get_progress", struct{}{}, &progress)
	if progress.Total != 4 || progress.Completed != 1 {
		t.Fatal("进度未反映扩展题库", progress)
	}
	for _, tc := range []struct {
		name string
		args any
	}{
		{"get_hint", map[string]any{"level": 5}},
		{"check_answer", assistant.CheckInput{Target: assistant.Target{LessonID: 1}, Revision: original.Revision}},
		{"reply", assistant.ReplyInput{SessionID: "old-session", RequestID: 1, Revision: original.Revision, Text: "提示"}},
		{"add_lessons", assistant.AddLessonsInput{SessionID: "old-session", Lessons: []catalog.Extension{extension}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "daily_vim_" + tc.name, Arguments: tc.args})
			if err != nil || !result.IsError {
				t.Fatalf("无效调用未返回工具错误：%+v, %v", result, err)
			}
		})
	}
}

func TestMCPListsToolsBeforeTrainerStarts(t *testing.T) {
	session := connectMCP(t, t.TempDir())
	if tools, err := session.ListTools(t.Context(), nil); err != nil || len(tools.Tools) != 7 {
		t.Fatal("训练器未启动时仍应能发现工具", tools, err)
	}
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "daily_vim_get_context", Arguments: map[string]any{}})
	if err != nil || !result.IsError {
		t.Fatalf("未启动训练器时缺少可操作的错误说明：%+v, %v", result, err)
	}
}
