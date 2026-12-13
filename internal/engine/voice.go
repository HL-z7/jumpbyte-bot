package engine

import (
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
)

const msgTypeVoice = 17

// 仅复用已有的抖音音频资源，普通文件上传的对象不能用于原生气泡。
func (v VoiceAsset) Valid() bool {
	const prefix = "douyin-user-audio-file/"
	if !strings.HasPrefix(v.Resource.URI, prefix) || len(v.Resource.URI) <= len(prefix) || len(v.Resource.URI) > 180 ||
		strings.ContainsAny(v.Resource.URI[len(prefix):], "/?#\\") || v.Duration < 1 || v.Duration > 60000 || len(v.Wave) > 128 ||
		len(v.Resource.URLs) == 0 || len(v.Resource.URLs) > 8 || len(v.Md5) != 32 {
		return false
	}
	if _, err := hex.DecodeString(v.Md5); err != nil {
		return false
	}
	for _, raw := range v.Resource.URLs {
		u, err := url.Parse(raw)
		if err != nil || len(raw) > 4096 || u.Scheme != "https" || u.User != nil || !strings.HasSuffix(u.Host, ".douyinstatic.com") || !strings.HasSuffix(u.Path, "/"+v.Resource.URI) {
			return false
		}
	}
	return true
}

func (c *Client) SendVoice(conv string, short uint64, v VoiceAsset) (SendResult, error) {
	if !v.Valid() {
		return SendResult{}, errors.New("需要有效的抖音语音资源")
	}
	return c.dispatchSend(conv, short, jsonNoEscape(v), msgTypeVoice)
}
