package engine

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestForwardInline(t *testing.T) {
	items := make([]ForwardItem, 10)
	for i := range items {
		items[i] = ForwardItem{Name: "演示", Text: "你好"}
	}
	items[9] = ForwardItem{Image: &ImageAsset{Oid: "a", Skey: "b"}}
	body, err := buildForward("7100000000000000123", "MS4test", "123", 123, 2, "记录", items, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	client := Client{CkUid: "7100000000000000123"}
	packet, _ := client.buildIMAPIBody("123", 123, body, convTypeGroup, msgTypeForward)
	if typ, ok := searchPath(decodeTop(packet), []int{8, 100, 6}); !ok || typ != 136 || wsAdaptContent(body, msgTypeForward) != body {
		t.Fatal("forward envelope")
	}
	if !strings.Contains(body, `"sec_sender":"MS4test"`) || !strings.Contains(body, `"sec_uid":"MS4test"`) || !strings.Contains(body, `"is_new_mr_share":1`) {
		t.Fatal("missing sender or version flag")
	}
	var card struct {
		Awe   int `json:"aweType"`
		Cover []struct {
			ID int64 `json:"msgid"`
		} `json:"list_content"`
		IDs []struct {
			ID int64 `json:"msg_id"`
		} `json:"msg_ids"`
		Inline []struct {
			ID      int64 `json:"server_message_id"`
			Sender  int64
			Content string
		} `json:"inline_content"`
	}
	if json.Unmarshal([]byte(body), &card) != nil || card.Awe != 13600 || len(card.Cover) != 3 || len(card.IDs) != 10 || len(card.Inline) != 10 {
		t.Fatal(body)
	}
	for i, m := range card.Inline {
		if m.ID != card.IDs[i].ID || i < 3 && card.Cover[i].ID != m.ID || i > 0 && m.ID <= card.Inline[i-1].ID || m.Sender != 7100000000000000123 || !json.Valid([]byte(m.Content)) {
			t.Fatal(m)
		}
	}
	if !strings.Contains(card.Inline[9].Content, "2702") {
		t.Fatal(card.Inline[9])
	}
	if _, err := buildForward("1", "", "123", 123, 2, "", []ForwardItem{{Text: strings.Repeat("a", 62000)}}, time.Now()); err != ErrForwardSize {
		t.Fatal(err)
	}
}
