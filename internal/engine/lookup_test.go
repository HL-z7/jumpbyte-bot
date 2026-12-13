package engine

import (
	"bytes"
	"strings"
	"testing"
)

func TestSharedAwemeAndLookup(t *testing.T) {
	c := Client{CkUid: "1"}
	const id = uint64(7718634939600000000)
	const jsonBody = `{"aweType":800,"itemId":7700123456789000001,"content_title":"视频标题"}`
	msg := concat(encodeLenDelimS(1, "123"), encodeFieldVarint(3, id), encodeFieldVarint(7, 42), encodeLenDelimS(8, jsonBody))
	var original IncomingMessage
	c.handleIncoming(encodeLenDelim(5, msg), func(m IncomingMessage) { original = m })
	if original.AweType != 800 || !strings.Contains(original.Text, "视频标题") || !strings.Contains(original.Text, "/7700123456789000001") || !bytes.Equal(original.RawPB, msg) {
		t.Fatal("shared video dropped")
	}
	raw := encodeLenDelim(6, encodeLenDelim(211, encodeLenDelim(1, encodeLenDelim(2, msg))))
	got, err := c.parseLookup(raw, "123", id)
	if err != nil || !bytes.Equal(got.RawPB, msg) || got.SenderID != "42" || got.Text != original.Text {
		t.Fatal("lookup", err)
	}
	if _, err = c.parseLookup(raw, "124", id); err == nil {
		t.Fatal("cross conversation")
	}
	if _, err = c.parseLookup(raw, "123", id+1); err == nil {
		t.Fatal("wrong id")
	}
	hint := jsonNoEscape(map[string]any{"refmsg_uid": "42", "refmsg_content": jsonBody})
	ref := concat(encodeFieldVarint(1, id), encodeLenDelimS(2, hint))
	reply := concat(encodeLenDelimS(1, "123"), encodeFieldVarint(3, id+1), encodeFieldVarint(7, 42), encodeLenDelimS(8, `{"text":"#jp取","aweType":703}`), encodeLenDelim(18, ref))
	var received IncomingMessage
	c.handleIncoming(encodeLenDelim(5, reply), func(m IncomingMessage) { received = m })
	r := received.Reference
	if r == nil || !bytes.Equal(r.SnapshotPB, ref) || len(r.SnapshotProto) != 2 || r.Message.Text != original.Text || r.Message.RawPB != nil {
		t.Fatal("snapshot")
	}
}
