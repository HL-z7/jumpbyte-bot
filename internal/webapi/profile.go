package webapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ProfileAvatar is only used on demand when IM lookup did not return an avatar.
func ProfileAvatar(cookie, sec string) (User, bool) {
	if !strings.HasPrefix(sec, "MS4") || len(sec) > 256 {
		return User{}, false
	}
	endpoint := "https://www.douyin.com/aweme/v1/web/user/profile/other/?aid=6383&device_platform=webapp&sec_user_id=" + url.QueryEscape(sec)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return User{}, false
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Referer", "https://www.douyin.com/")
	req.Header.Set("Cookie", cookie)
	client := *webHTTP
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return User{}, false
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return User{}, false
	}
	return parseProfile(io.LimitReader(res.Body, 2<<20), sec)
}

func parseProfile(r io.Reader, sec string) (User, bool) {
	type asset struct {
		URLs []string `json:"url_list"`
	}
	var data struct {
		Status int `json:"status_code"`
		User   struct {
			UID    json.RawMessage `json:"uid"`
			Sec    string          `json:"sec_uid"`
			Remark string          `json:"remark_name"`
			Name   string          `json:"nickname"`
			Large  asset           `json:"avatar_larger"`
			Medium asset           `json:"avatar_medium"`
			Thumb  asset           `json:"avatar_thumb"`
		} `json:"user"`
	}
	if json.NewDecoder(r).Decode(&data) != nil || data.Status != 0 {
		return User{}, false
	}
	u := data.User
	if u.Sec != "" && u.Sec != sec {
		return User{}, false
	}
	uid := strings.Trim(string(u.UID), "\"")
	if uid == "null" {
		uid = ""
	}
	for _, a := range []asset{u.Large, u.Medium, u.Thumb} {
		for _, s := range a.URLs {
			if strings.HasPrefix(s, "https://") {
				return User{UID: uid, SecUID: sec, Nickname: u.Name, Remark: u.Remark, Avatar: s}, true
			}
		}
	}
	if u.Name != "" && uid != "" {
		return User{UID: uid, SecUID: sec, Nickname: u.Name, Remark: u.Remark}, true
	}
	return User{}, false
}
