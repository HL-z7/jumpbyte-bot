package gateway

import (
	"encoding/json"
	"errors"
	"gobot/internal/engine"
)

func (g *Gateway) actionSendForward(in map[string]any, staged bool) any {
	conv, short, msg := g.resolveConv(in)
	if msg != "" {
		return errMsg(400, msg)
	}
	raw, ok := in["items"].([]any)
	if !ok || len(raw) == 0 {
		return errMsg(400, "items 不能为空")
	}
	if len(raw) > engine.MaxForwardItems {
		return errMsg(413, engine.ErrForwardSize.Error())
	}
	data, err := json.Marshal(raw)
	var items []engine.ForwardItem
	if err != nil || json.Unmarshal(data, &items) != nil {
		return errMsg(400, "items 格式错误")
	}
	for _, item := range items {
		if item.Image == nil && item.Text == "" || item.Image != nil && (item.Image.Oid == "" || item.Image.Skey == "" || item.Text != "") {
			return errMsg(400, "每条记录需提供文本或已上传的图片")
		}
	}
	var result engine.SendResult
	if staged {
		sender, ok := g.eng.(interface {
			SendStagedForward(string, uint64, string, []engine.ForwardItem) (engine.SendResult, error)
		})
		if !ok {
			return errMsg(501, "不支持自聊中转")
		}
		result, err = sender.SendStagedForward(conv, short, getStr(in, "title"), items)
		if errors.Is(err, engine.ErrStage) {
			return errMsg(422, err.Error())
		}
	} else {
		result, err = g.eng.SendForward(conv, short, getStr(in, "title"), items)
	}
	if errors.Is(err, engine.ErrForwardSize) {
		return errMsg(413, err.Error())
	}
	if err != nil {
		return errMsg(500, err.Error())
	}
	return okData(result)
}
