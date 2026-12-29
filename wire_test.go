package anthropic

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/goloop/ai"
)

// A replayed tool call always carries its input, an empty object when the
// call took no arguments.
func TestToolUseAlwaysCarriesInput(t *testing.T) {
	c := &Client{maxTokens: 1024}
	for _, input := range []json.RawMessage{nil, json.RawMessage("null"), json.RawMessage(`{"a":1}`)} {
		wr, err := c.buildRequest(&ai.Request{Model: "m", Messages: []ai.Message{
			ai.UserText("hi"),
			{Role: ai.RoleAssistant, Parts: []ai.Part{ai.ToolUse{ID: "t1", Name: "now", Input: input}}},
			{Role: ai.RoleTool, Parts: []ai.Part{ai.ToolResult{ID: "t1", Content: "noon"}}},
		}}, false)
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(wr)
		if err != nil {
			t.Fatal(err)
		}
		want := `"input":{}`
		if len(input) > 4 {
			want = `"input":{"a":1}`
		}
		if !strings.Contains(string(body), want) {
			t.Errorf("input %q: request lacks %s: %s", input, want, body)
		}
	}
}

func TestStreamErrorStatus(t *testing.T) {
	for typ, want := range map[string]int{
		"overloaded_error": 529, "rate_limit_error": http.StatusTooManyRequests,
		"authentication_error": http.StatusUnauthorized, "permission_error": http.StatusForbidden,
		"not_found_error": http.StatusNotFound, "request_too_large": http.StatusRequestEntityTooLarge,
		"invalid_request_error": http.StatusBadRequest, "api_error": http.StatusInternalServerError,
		"billing_error": http.StatusPaymentRequired, "timeout_error": http.StatusGatewayTimeout,
		"something_new": 0,
	} {
		if got := streamErrorStatus(typ); got != want {
			t.Errorf("%s -> %d, want %d", typ, got, want)
		}
	}
}
