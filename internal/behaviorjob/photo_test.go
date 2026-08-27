package behaviorjob

import (
	"os"
	"strings"
	"testing"
)

// TestDigestAuthorization 验证海康常见 Digest qop=auth challenge 可生成完整请求头。
func TestDigestAuthorization(t *testing.T) {
	header, err := digestAuthorization(`Digest realm="camera", nonce="abc", qop="auth", opaque="xyz"`, "admin", "secret", "GET", "/snapshot.jpg")
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"Digest ", `username="admin"`, `realm="camera"`, `nonce="abc"`, `uri="/snapshot.jpg"`, "qop=auth", "nc=00000001", `opaque="xyz"`} {
		if !strings.Contains(header, marker) {
			t.Fatalf("Digest 请求头缺少 %q: %s", marker, header)
		}
	}
}

// TestFilePhotoStorage 验证抓图文件只能以随机安全名称保存和读取。
func TestFilePhotoStorage(t *testing.T) {
	storage := NewFilePhotoStorage(t.TempDir())
	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01, 0x01, 0x00}
	name, err := storage.Save(jpeg, "image/jpeg")
	if err != nil {
		t.Fatal(err)
	}
	if !safePhotoName.MatchString(name) {
		t.Fatalf("抓图文件名不安全: %s", name)
	}
	body, contentType, err := storage.Open(name)
	if err != nil || contentType != "image/jpeg" || len(body) != len(jpeg) {
		t.Fatalf("读取抓图失败: type=%s len=%d err=%v", contentType, len(body), err)
	}
	if _, _, err := storage.Open("../" + name); !os.IsNotExist(err) {
		t.Fatalf("目录穿越必须按不存在处理: %v", err)
	}
}
