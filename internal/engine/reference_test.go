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
