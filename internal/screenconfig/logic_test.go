package screenconfig

import "testing"

// TestValidateDocument 验证前端必需字段类型，避免保存后编辑页因 elements 类型错误而崩溃。
func TestValidateDocument(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "valid page", body: `{"title":"","elements":[],"commonStyle":{}}`},
		{name: "missing elements", body: `{"commonStyle":{}}`, wantErr: true},
		{name: "null elements", body: `{"elements":null,"commonStyle":{}}`, wantErr: true},
		{name: "null style", body: `{"elements":[],"commonStyle":null}`, wantErr: true},
		{name: "not object", body: `[]`, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validateDocument([]byte(test.body)); (err != nil) != test.wantErr {
				t.Fatalf("validateDocument() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
