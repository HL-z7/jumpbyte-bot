package engine

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxStagedItems = 20

var ErrStage = errors.New("自聊中转未完成，尚未发送到目标会话")

func (c *Client) learnSelfConversation(conv Conversation) {
	if !isDigits(c.CkUid) || conv.ConvType != convTypeSingle || conv.ConvID != "0:1:"+c.CkUid+":"+c.CkUid || len(conv.Members) == 0 {
		return
	}
	for _, member := range conv.Members {
		if member.UID != c.CkUid {
			return
		}
	}
	if id := ParseUint(conv.ShortID); id != 0 {
		c.selfShort.Store(id)
	}
}

func stageTexts(items []ForwardItem) ([]string, error) {
	if len(items) == 0 || len(items) > MaxStagedItems {
		return nil, ErrForwardSize
	}
	lines := make([]string, len(items))
	for i, item := range items {
		text := strings.TrimSpace(item.Text)
		if item.Image != nil || item.Video != nil {
			if !item.Valid() {
				return nil, ErrStage
			}
			continue
		}
		if text == "" {
			return nil, ErrStage
		}
		if name := strings.TrimSpace(item.Name); name != "" {
			text = name + "：" + text
		}
		if utf8.RuneCountInString(text) > 1500 {
			return nil, ErrForwardSize
		}
		lines[i] = text
	}
	return lines, nil
}

// Only the final dispatch targets the requested conversation. Never retry a
// write when the receipt is ambiguous, including writes to the self chat.
func (c *Client) SendStagedForward(target string, targetShort uint64, title string, items []ForwardItem) (SendResult, error) {
	var zero SendResult
	lines, err := stageTexts(items)
	if err != nil {
		return zero, err
	}
	if !isDigits(c.CkUid) || target == "" {
		return zero, ErrStage
	}
	if !c.staging.CompareAndSwap(false, true) {
		return zero, ErrStage
	}
	defer c.staging.Store(false)
	origin := "0:1:" + c.CkUid + ":" + c.CkUid
	if c.selfShort.Load() == 0 || c.selfSecUID.Load() == nil {
		if _, err = c.ListConversations(200); err != nil {
			return zero, ErrStage
		}
	}
	short := c.selfShort.Load()
	sec := c.selfSecUID.Load()
	if short == 0 || sec == nil || *sec == "" {
		return zero, ErrStage
	}
	if _, err = buildForward(c.CkUid, *sec, origin, short, convTypeSingle, title, items, time.Now()); err != nil {
		return zero, err
	}
	for i, line := range lines {
		var receipt SendResult
		item := items[i]
		switch {
		case item.Image != nil:
			receipt, err = c.SendImageResult(origin, short, *item.Image)
		case item.Video != nil:
			receipt, err = c.dispatchSend(origin, short, jsonNoEscape(item.Video), msgTypeVideo)
		default:
			receipt, err = c.SendTextEx(origin, short, line)
		}
		if err != nil || ParseUint(receipt.ServerMsgID) == 0 {
			return zero, fmt.Errorf("%w（第 %d 条）", ErrStage, i+1)
		}
		for attempt := 0; attempt < 3; attempt++ {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt) * 300 * time.Millisecond)
			}
			items[i].origin, err = c.selfOrigin(origin, short, ParseUint(receipt.ServerMsgID), line, item)
			if err == nil {
				break
			}
		}
		if err != nil {
			return zero, fmt.Errorf("%w（第 %d 条回读失败）", ErrStage, i+1)
		}
	}
	body, err := buildForward(c.CkUid, *sec, origin, short, convTypeSingle, title, items, time.Now())
	if err != nil {
		return zero, err
	}
	_, targetShort = c.resolveConvSend(target, targetShort)
	return c.dispatchSend(target, targetShort, body, msgTypeForward)
}
