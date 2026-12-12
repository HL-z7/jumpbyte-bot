package gateway

import (
	"gobot/internal/engine"
	"net/http/httptest"
	"testing"
)

func (f *fakeSender) SendForward(conv string, short uint64, title string, items []engine.ForwardItem) (engine.SendResult, error) {
	f.forwards++
	f.items = items
	f.lastConv = conv
	f.lastShort = short
	return engine.SendResult{ServerMsgID: "123"}, nil
}
func TestSendForward(t *testing.T) {
	g, f := newTestGW()
	ts := httptest.NewServer(g.handler())
	defer ts.Close()
	const path = "/api/send_forward"
	_, bad := post(t, ts.URL, path, "tok123", `{"conv_id":"123","items":[{}]}`)
	if bad["code"] != float64(400) || f.forwards != 0 {
		t.Fatal(bad)
	}
	_, res := post(t, ts.URL, path, "tok123", `{"conv_id":"123","conv_short_id":"7000000000000000012","items":[{"nickname":"测试","text":"第一条"},{"image":{"oid":"a","skey":"b"}}]}`)
	if res["code"] != float64(0) || f.forwards != 1 || len(f.items) != 2 || f.lastShort != 7000000000000000012 || f.lastConv != "123" {
		t.Fatal(res)
	}
}
