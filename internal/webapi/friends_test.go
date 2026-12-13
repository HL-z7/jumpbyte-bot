package webapi

import (
	"strings"
	"testing"
)

func TestMutualOnly(t *testing.T) {
	p, err := parseFriends(strings.NewReader(`{"status_code":0,"has_more":1,"followings":[{"uid":7100000000000000123,"nickname":"甲","remark_name":"备注","follower_status":1},{"uid":"2","follower_status":0}]}`), 20)
	if err != nil || len(p.Friends) != 1 || p.Friends[0].UID != "7100000000000000123" || p.Friends[0].Remark != "备注" || !p.More || p.Next != 22 {
		t.Fatal(p, err)
	}
	for _, s := range []string{`{"status_code":8,"followings":[]}`, `{"status_code":0,"followings":[{"uid":1}],"has_more":false}`, `{"status_code":0,"followings":[],"has_more":1}`} {
		if _, err := parseFriends(strings.NewReader(s), 0); err == nil {
			t.Fatal(s)
		}
	}
}
func TestProfileWithoutAvatar(t *testing.T) {
	u, ok := parseProfile(strings.NewReader(`{"user":{"uid":"2","nickname":"甲","remark_name":"乙"}}`), "MS4x")
	if !ok || u.Remark != "乙" || u.Nickname != "甲" {
		t.Fatal(u)
	}
}
