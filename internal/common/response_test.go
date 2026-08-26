package common

import (
	"encoding/json"
	"testing"
)

func TestNewResponse(t *testing.T) {
	response := NewResponse(CodeOK, "ok", map[string]bool{"ok": true}, "ignored")
	if response.Code != int(CodeOK) || response.Msg != "ok" {
		t.Fatalf("unexpected response metadata: %+v", response)
	}
	data, ok := response.Data.(map[string]bool)
	if !ok || !data["ok"] {
		t.Fatalf("unexpected response data: %#v", response.Data)
	}

	encoded, err := json.Marshal(NewResponse(CodeNotLoggedIn, "未登录"))
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	if string(encoded) != `{"code":1002,"msg":"未登录"}` {
		t.Fatalf("unexpected JSON: %s", encoded)
	}
}
