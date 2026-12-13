package engine

import (
	"strings"
	"testing"
)

func TestNativeVoice(t *testing.T) {
	v := VoiceAsset{Duration: 2400, Md5: strings.Repeat("a", 32)}
	v.Resource.URI = "douyin-user-audio-file/test"
	v.Resource.URLs = []string{"https://sf26-sign.douyinstatic.com/" + v.Resource.URI + "?v=1"}
	if !v.Valid() {
		t.Fatal("voice rejected")
	}
	v.Resource.URI = "tos-cn/test"
	if v.Valid() {
		t.Fatal("invalid storage")
	}
	v.Resource.URI = "douyin-user-audio-file/test"
	v.Resource.URLs = []string{"https://example.org/" + v.Resource.URI}
	if v.Valid() {
		t.Fatal("wrong host")
	}
	v.Resource.URLs = []string{"https://sf26-sign.douyinstatic.com/douyin-user-audio-file/another"}
	if v.Valid() {
		t.Fatal("wrong file")
	}
}
