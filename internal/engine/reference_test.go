package engine

import (
	"bytes"
	"testing"
)

func TestQuotedMessage(t *testing.T) {
	msg := encodeLenDelim(1, []byte("123"))
	msg = append(msg, encodeFieldVarint(3, 9999999999999999999)...)
	msg = append(msg, encodeFieldVarint(7, 42)...)
	msg = append(msg, encodeLenDelim(8, []byte(`{"content":"#jp取","refmsg_uid":1234567890123456789,"refmsg_content":"{\"aweType\":2702,\"resource_url\":{\"skey\":\"test\",\"md5\":\"abc\"}}"}`))...)
	c := Client{CkUid: "11"}
	var got IncomingMessage
	c.handleIncoming(encodeLenDelim(5, msg), func(m IncomingMessage) { got = m })
	if got.Text != "#jp取" || got.ServerMsgID != 9999999999999999999 || len(got.Proto) != 4 || !bytes.Equal(got.RawPB, msg) {
		t.Fatalf("event: %+v", got)
	}
	ref := got.Reference
	if ref == nil || ref.UID != "1234567890123456789" || ref.Message.Image == nil || ref.Message.Image.Md5 != "abc" {
		t.Fatalf("quote: %+v", ref)
	}
}

func TestAndroidReference(t *testing.T) {
	ref := concat(encodeFieldVarint(1, 7600000000000000123), encodeLenDelimS(2, "原文"), encodeFieldVarint(5, 15))
	msg := concat(encodeLenDelimS(1, "123"), encodeFieldVarint(3, 90), encodeFieldVarint(7, 42), encodeLenDelimS(8, `{"aweType":700,"text":"#jp取"}`), encodeLenDelim(18, ref))
	c := Client{CkUid: "11"}
	var got IncomingMessage
	c.handleIncoming(encodeLenDelim(8, encodeLenDelim(6, encodeLenDelim(500, encodeLenDelim(5, msg)))), func(m IncomingMessage) { got = m })
	if got.Reference == nil || got.Reference.ID != "7600000000000000123" || got.Reference.Message.Text != "原文" || got.Text != "#jp取" || !bytes.Equal(got.RawPB, msg) {
		t.Fatalf("%+v", got)
	}
}
