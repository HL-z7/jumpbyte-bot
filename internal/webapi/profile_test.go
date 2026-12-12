package webapi

import (
	"strings"
	"testing"
)

func TestProfileAvatar(t *testing.T) {
	const body = `{"user":{"uid":7100000000000000123,"sec_uid":"MS4abc","avatar_thumb":{"url_list":["https://example.com/a"]}}}`
	u, ok := parseProfile(strings.NewReader(body), "MS4abc")
	if !ok || u.UID != "7100000000000000123" || u.Avatar != "https://example.com/a" {
		t.Fatal(u)
	}
	if _, ok := parseProfile(strings.NewReader(body), "MS4xyz"); ok {
		t.Fatal("mismatch")
	}
}
