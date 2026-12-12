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

func TestAndroidSnapshotIsNotAnEvent(t *testing.T) {
	for _, body := range []string{
		`{"aweType":507,"display_name":"续火花","url":{"url_list":["https://example.com/fire.gif"]}}`,
		`{"aweType":13600,"title":"聊天记录","msg_ids":[{"msg_id":7600000000000000123}],"inline_content":[]}`,
	} {
		hint := jsonNoEscape(map[string]any{"content": "#jp取", "refmsg_uid": "42", "refmsg_content": body})
		ref := concat(encodeFieldVarint(1, 7600000000000000123), encodeLenDelimS(2, hint))
		msg := concat(encodeLenDelimS(1, "123"), encodeFieldVarint(3, 90), encodeFieldVarint(5, 123), encodeFieldVarint(7, 42), encodeLenDelimS(8, `{"aweType":703,"text":"#jp取"}`), encodeLenDelim(18, ref))
		box := concat(encodeLenDelim(5, msg), encodeLenDelim(15, ref))
		client := Client{CkUid: "11"}
		items := client.extractChatItems(encodeLenDelim(8, encodeLenDelim(6, encodeLenDelim(500, box))), "11")
		if len(items) != 1 || items[0].text != "#jp取" || items[0].shortID != 123 || items[0].reference == nil {
			t.Fatal(items)
		}
		quoted := items[0].reference.Message
		if quoted.AweType == 507 {
			if quoted.Emoji == nil || quoted.Emoji.URL != "https://example.com/fire.gif" || quoted.Emoji.DisplayName != "续火花" {
				t.Fatal(quoted)
			}
		} else if !bytes.Contains([]byte(quoted.ForwardJSON), []byte("7600000000000000123")) {
			t.Fatal(quoted)
		}
	}
}
