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
	origin *forwardOrigin
	Name   string      `json:"nickname"`
	Text   string      `json:"text"`
	Video  *VideoAsset `json:"video,omitempty"`
	Image  *ImageAsset `json:"image,omitempty"`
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

// 仅从已校验的机器人自聊回执填充，外部 JSON 不能指定任意人的消息。
type forwardOrigin struct {
	id, created, index, version, status uint64
	content                             string
}

func (c *Client) selfOrigin(conv string, short, id uint64, expected string, item ForwardItem) (*forwardOrigin, error) {
	if conv != "0:1:"+c.CkUid+":"+c.CkUid || short == 0 || id == 0 {
		return nil, fmt.Errorf("自聊标识无效")
	}
	msg, err := c.LookupMessage(conv, short, id)
	typ := msgTypeText
	match := msg.Text == expected && msg.AweType == 700
	switch {
	case item.Image != nil:
		typ = msgTypeImage
		match = msg.Image != nil && msg.Image.Oid == item.Image.Oid
	case item.Video != nil:
		typ = msgTypeVideo
		match = msg.Video != nil && msg.Video.Tkey == item.Video.Video.Tkey

	}
	if err != nil || msg.SenderID != c.CkUid || !match {
		return nil, fmt.Errorf("自聊原文校验失败")
	}
	fields := decodeTop(msg.RawPB)
	if firstVarint(fields, 5) != short || firstVarint(fields, 6) != uint64(typ) || firstVarint(fields, 10) == 0 {
		return nil, fmt.Errorf("原消息元数据不完整")
	}
	return &forwardOrigin{id: id, created: firstVarint(fields, 10), index: firstVarint(fields, 17), version: firstVarint(fields, 11), status: firstVarint(fields, 12), content: firstStr(fields, 8)}, nil
}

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
		stamp := uint64(now.UnixMilli() - int64(len(items)-1-i))
		id := stamp * 1000000
		position, version, status := uint64(i+1), uint64(0), uint64(0)
		name := strings.TrimSpace(item.Name)
		text := strings.TrimSpace(item.Text)
		typ, awe := msgTypeText, 700
		var content string
		if item.Video != nil {
			typ, awe, text = msgTypeVideo, 0, "[视频]"
			content = jsonNoEscape(item.Video)
		} else if item.Image != nil {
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
		if o := item.origin; o != nil {
			id, stamp, position, version, status, content = o.id, o.created, o.index, o.version, o.status, o.content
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
			"index_in_conversation_v2": position, "content": content, "ext": object{}, "status": status, "version": version, "degrade_info": "",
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
func (i ForwardItem) Valid() bool {
	n := 0
	if i.Text != "" {
		n++
	}
	if i.Image != nil {
		n++
		if i.Image.Oid == "" || i.Image.Skey == "" {
			return false
		}
	}
	if i.Video != nil {
		n++
		if i.Video.Video.Tkey == "" || len(i.Video.Video.Skey) != 32 || i.Video.Poster.Oid == "" || i.Video.Poster.Skey == "" {
			return false
		}
	}
	return n == 1
}
