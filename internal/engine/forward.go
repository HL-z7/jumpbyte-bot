package engine

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const msgTypeForward = 136
const MaxForwardItems = 200

var ErrForwardSize = errors.New("合并转发超出内嵌正文限制")

type ForwardItem struct {
	Name  string      `json:"nickname"`
	Text  string      `json:"text"`
	Image *ImageAsset `json:"image,omitempty"`
}

func (c *Client) SendForward(conv string, short uint64, title string, items []ForwardItem) (SendResult, error) {
	kind, short := c.resolveConvSend(conv, short)
	sec := ""
	if cached := c.selfSecUID.Load(); cached != nil {
		sec = *cached
	}
	body, err := buildForward(c.CkUid, sec, conv, short, kind, title, items, time.Now())
	if err != nil {
		return SendResult{}, err
	}
	return c.dispatchSend(conv, short, body, msgTypeForward)
}

// 这些是机器人生成的正文，没有已发布的原始消息。ID 只用于卡片内的索引关联。
func buildForward(self, sec, conv string, short uint64, kind int, title string, items []ForwardItem, now time.Time) (string, error) {
	uid, err := strconv.ParseInt(self, 10, 64)
	if err != nil || uid <= 0 {
		return "", fmt.Errorf("无效的机器人 UID")
	}
	if len(items) == 0 || len(items) > MaxForwardItems {
		return "", ErrForwardSize
	}
	if title == "" {
		title = "聊天记录"
	}
	type object = map[string]any
	var preview, index, inline []object
	for i, item := range items {
		stamp := now.UnixMicro() - int64(len(items)-1-i)
		id := stamp * 1000
		name := strings.TrimSpace(item.Name)
		text := strings.TrimSpace(item.Text)
		typ, awe := msgTypeText, 700
		var content string
		if item.Image != nil {
			if item.Image.Oid == "" || item.Image.Skey == "" {
				return "", fmt.Errorf("图片缺少资源标识")
			}
			typ, awe, text = msgTypeImage, 2702, "[图片]"
			content = imageContent(*item.Image)
		} else {
			if text == "" {
				return "", fmt.Errorf("转发内容为空")
			}
			body := text
			if name != "" {
				body = name + "：" + text
			}
			content = jsonNoEscape(imapiTextContent{AweType: awe, RichTextInfos: []any{}, Text: body})
		}
		if i < 3 {
			if r := []rune(text); len(r) > 64 {
				text = string(r[:63]) + "…"
			}
			preview = append(preview, object{"msgid": id, "nick_name": name, "text": text})
		}
		index = append(index, object{"msg_id": id, "msg_type": typ, "awe_type": awe, "uid": uid, "sec_uid": sec, "ref_msg_invisible": 0, "create_time": stamp, "show_flag": true})
		inline = append(inline, object{
			"server_message_id": id, "sender": uid, "sec_sender": sec, "message_type": typ, "create_time": stamp,
			"conversation_id": conv, "conversation_short_id": short, "conversation_type": kind,
			"index_in_conversation_v2": i + 1, "content": content, "ext": object{}, "status": 0, "version": 0,
		})
	}
	body := jsonNoEscape(object{
		"aweType": 13600, "title": title, "origin_conv_id": short,
		"is_new_mr_share": 1, "new_mr_share_version": 1,
		"list_content": preview, "msg_ids": index, "inline_content": inline,
	})
	if len(body) > 60*1024 {
		return "", ErrForwardSize
	}
	return body, nil
}
