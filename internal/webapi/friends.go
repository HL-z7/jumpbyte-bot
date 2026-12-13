package webapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type Friend struct {
	UID      string `json:"uid"`
	SecUID   string `json:"sec_uid"`
	Nickname string `json:"nickname"`
	Remark   string `json:"remark,omitempty"`
}

type FriendPage struct {
	Friends []Friend `json:"friends"`
	Next    int      `json:"next_offset"`
	More    bool     `json:"has_more"`
}

// Only request the logged-in account's own following list. Never treat a
// conversation, a group membership or a one-way follow as mutual friendship.
func MutualFriends(cookie, uid, sec string, offset int) (FriendPage, error) {
	if uid == "" || sec == "" || offset < 0 || offset > 100000 {
		return FriendPage{}, errors.New("账号资料或分页参数无效")
	}
	q := url.Values{"aid": {"6383"}, "device_platform": {"webapp"}, "user_id": {uid}, "sec_user_id": {sec}, "count": {"20"}, "offset": {strconv.Itoa(offset)}, "source_type": {"4"}, "max_time": {"0"}, "min_time": {"0"}}
	req, err := http.NewRequest(http.MethodGet, "https://www.douyin.com/aweme/v1/web/user/following/list/?"+q.Encode(), nil)
	if err != nil {
		return FriendPage{}, err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Referer", "https://www.douyin.com/")
	req.Header.Set("Cookie", cookie)
	client := *webHTTP
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return FriendPage{}, errors.New("读取关注列表失败")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return FriendPage{}, errors.New("关注列表不可用")
	}
	return parseFriends(io.LimitReader(res.Body, 4<<20), offset)
}

func parseFriends(r io.Reader, offset int) (FriendPage, error) {
	var body struct {
		Status *int            `json:"status_code"`
		More   json.RawMessage `json:"has_more"`
		Rows   []struct {
			UID      json.RawMessage `json:"uid"`
			Sec      string          `json:"sec_uid"`
			Name     string          `json:"nickname"`
			Remark   string          `json:"remark_name"`
			Follower *int            `json:"follower_status"`
			Mutual   bool            `json:"is_friend"`
		} `json:"followings"`
	}
	if json.NewDecoder(r).Decode(&body) != nil || body.Status == nil {
		return FriendPage{}, errors.New("关注列表响应无效")
	}
	if *body.Status == 8 {
		return FriendPage{}, errors.New("抖音网页端未登录，IM 在线状态不代表网页授权")
	}
	if *body.Status != 0 || body.Rows == nil {
		return FriendPage{}, errors.New("当前登录会话无法读取网页关注列表")
	}
	page := FriendPage{Friends: []Friend{}, Next: offset + len(body.Rows)}
	switch string(body.More) {
	case "true", "1":
		page.More = true
	case "false", "0":
	default:
		return FriendPage{}, errors.New("缺少分页信息")
	}
	if page.More && len(body.Rows) == 0 {
		return FriendPage{}, errors.New("关注列表分页异常")
	}
	for _, row := range body.Rows {
		if !row.Mutual && row.Follower == nil {
			return FriendPage{}, errors.New("缺少互关信息")
		}
		if !row.Mutual && *row.Follower != 1 {
			continue
		}
		id := strings.Trim(string(row.UID), "\"")
		if _, err := strconv.ParseUint(id, 10, 64); err != nil || id == "0" {
			return FriendPage{}, errors.New("好友标识无效")
		}
		page.Friends = append(page.Friends, Friend{UID: id, SecUID: row.Sec, Nickname: row.Name, Remark: row.Remark})
	}
	return page, nil
}
