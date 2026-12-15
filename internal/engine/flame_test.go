package engine

import (
	"testing"
	"time"
)

func TestConversationFlame(t *testing.T) {
	raw := `{"flame_infos":[{"start":1,"end":20,"days":2},{"start":20,"end":4102444800,"days":414,"state":3,"text":"重燃中 1/3"}]}`
	cv := decodeTop(concat(encodeFieldVarint(3, 1), encodeLenDelim(50, encodeKvPair(11, "a:consecutive_chat_data", raw))))
	f := parseConversation(cv).Flame
	if f == nil || f.Days != 414 || f.State != 3 || f.Progress != "1/3" || f.Until <= time.Now().Unix() {
		t.Fatal(f)
	}
	if flameAt(raw, 4102444800) != nil || flameAt("bad", 1) != nil {
		t.Fatal("expired")
	}
	f = flameAt(`{"consecutive_count_info":{"consecutive_count":23,"expire_time":42}}`, 41)
	if f == nil || f.Days != 23 || f.State != 0 {
		t.Fatal(f)
	}
}
