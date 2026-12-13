package engine

import (
	"errors"
	"strconv"
)

const maxMessagePB = 256 << 10

// IM cmd 211: GetMessageByIdResponseBody.msg_info.body is the original
// MessageBody. The reference_info on a reply is a different protobuf.
func (c *Client) LookupMessage(conv string, short, id uint64) (IncomingMessage, error) {
	kind, short := c.resolveConvSend(conv, short)
	if conv == "" || short == 0 || id == 0 {
		return IncomingMessage{}, errors.New("缺少会话或消息标识")
	}
	inner := concat(encodeLenDelimS(1, conv), encodeFieldVarint(2, uint64(kind)), encodeFieldVarint(3, short), encodeFieldVarint(4, id), encodeFieldVarint(5, 0))
	raw, err := c.postIMAPIRaw("https://imapi.douyin.com/v1/message/get_message_by_server_id", c.buildEnvelope(211, 211, inner, "0"))
	if err != nil {
		return IncomingMessage{}, errors.New("无法读取原消息")
	}
	return c.parseLookup(raw, conv, id)
}

func (c *Client) parseLookup(raw []byte, conv string, id uint64) (IncomingMessage, error) {
	top := decodeTop(raw)
	if firstVarint(top, 3) != 0 {
		return IncomingMessage{}, errors.New("平台拒绝读取原消息")
	}
	info := firstMsg(firstMsg(firstMsg(top, 6), 211), 1)
	for _, f := range info {
		if f.Field != 2 || f.Type != "message" || len(f.VBytes) == 0 || len(f.VBytes) > maxMessagePB {
			continue
		}
		body := f.VMsg
		if firstStr(body, 1) != conv || firstVarint(body, 3) != id || firstVarint(body, 7) == 0 {
			continue
		}
		msg := IncomingMessage{ConvID: conv, ServerMsgID: id, SenderID: strconv.FormatUint(firstVarint(body, 7), 10), RawPB: f.VBytes, Proto: fieldsToTree(body)}
		var out []chatItem
		c.collectChat(body, f.VBytes, &out, "", "", "", c.CkUid)
		if len(out) == 1 {
			it := out[0]
			msg.Text, msg.AweType, msg.ForwardJSON = it.text, it.aweType, it.forwardJSON
			msg.Voice = it.voice
			msg.Image, msg.Video, msg.Emoji = it.image, it.video, it.emoji
		}
		return msg, nil
	}
	return IncomingMessage{}, errors.New("原消息不可用或无法匹配")
}
