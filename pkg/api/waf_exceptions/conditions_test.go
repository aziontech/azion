package wafexceptions

import (
	"encoding/json"
	"testing"
)

func TestParseConditions(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantLen int
		wantErr bool
	}{
		{name: "generic condition", raw: `[{"match":"any_url"}]`, want: `[{"match":"any_url"}]`, wantLen: 1},
		{name: "specific condition", raw: `[{"match":"specific_query_string_name","name":"q"}]`, want: `[{"match":"specific_query_string_name","name":"q"}]`, wantLen: 1},
		{name: "empty array", raw: `[]`, want: `[]`, wantLen: 0},
		{name: "object instead of array", raw: `{"match":"any_url"}`, wantErr: true},
		{name: "unknown match", raw: `[{"match":"bogus"}]`, wantErr: true},
		{name: "missing match", raw: `[{"name":"q"}]`, wantErr: true},
		{name: "invalid json", raw: `[{`, wantErr: true},
		{name: "null", raw: `null`, wantErr: true},
		{name: "null with spaces", raw: ` null `, wantErr: true},
		{name: "null element", raw: `[null]`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseConditions(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("expected %d conditions, got %d", tt.wantLen, len(got))
			}
			b, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(b) != tt.want {
				t.Fatalf("expected %s, got %s", tt.want, b)
			}
		})
	}
}
