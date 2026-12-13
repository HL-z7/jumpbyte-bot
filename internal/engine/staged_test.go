package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type stageTransport func(*http.Request) (*http.Response, error)

func (f stageTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestStageTargetOnce(t *testing.T) {
	const self = "0:1:42:42"
	c := New("", "42", "")
	sec := "MS4self"
	c.selfSecUID.Store(&sec)
	cv := Conversation{ConvType: 1, ConvID: self, ShortID: "123", Members: []ConvMember{{UID: "11"}}}
	c.learnSelfConversation(cv)
	if c.selfShort.Load() != 0 {
		t.Fatal("peer accepted")
	}
	cv.Members[0].UID = "42"
	c.learnSelfConversation(cv)
	if c.selfShort.Load() != 123 {
		t.Fatal("missing self")
	}
	save := imHTTP
	defer func() { imHTTP = save }()
	written := map[uint64]string{}
	types := map[uint64]uint64{}
	targets := 0
	checks := 0
	imHTTP = &http.Client{Transport: stageTransport(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		box := firstMsg(decodeTop(b), 8)
		var response []byte
		if req := firstMsg(box, 100); req != nil {
			id := uint64(8000000000000000001 + len(written))
			switch firstStr(req, 1) {
			case self:
				if firstVarint(req, 3) != 123 || firstVarint(req, 6) != []uint64{7, 7, 27, 30}[len(written)] {
					t.Fatal("wrong self envelope")
				}
				types[id] = firstVarint(req, 6)
				written[id] = firstStr(req, 4)
			case "789":
				targets++
				if firstVarint(req, 3) != 789 || firstVarint(req, 6) != 136 {
					t.Fatal("wrong target")
				}
				var card struct {
					Origin uint64 `json:"origin_conv_id"`
					Inline []struct {
						ID      uint64 `json:"server_message_id"`
						Type    uint64 `json:"message_type"`
						Content string
						Conv    string `json:"conversation_id"`
					} `json:"inline_content"`
				}
				if json.Unmarshal([]byte(firstStr(req, 4)), &card) != nil || card.Origin != 123 || len(card.Inline) != 4 {
					t.Fatal("bad card")
				}
				for _, x := range card.Inline {
					if x.Type != types[x.ID] || x.Conv != self || x.Content != written[x.ID] || x.Content == "" {
						t.Fatal("unverified source")
					}
				}
			default:
				t.Fatal("unintended destination")
			}
			response = encodeLenDelim(6, encodeLenDelim(100, encodeFieldVarint(1, id)))
		} else {
			req := firstMsg(box, 211)
			id := firstVarint(req, 4)
			checks++
			if firstStr(req, 1) != self || written[id] == "" {
				t.Fatal("bad lookup")
			}
			row := concat(encodeLenDelimS(1, self), encodeFieldVarint(3, id), encodeFieldVarint(5, 123), encodeFieldVarint(6, types[id]), encodeFieldVarint(7, 42), encodeLenDelimS(8, written[id]), encodeFieldVarint(10, 1700000000000))
			response = encodeLenDelim(6, encodeLenDelim(211, encodeLenDelim(1, encodeLenDelim(2, row))))
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(response))}, nil
	})}
	pic := ImageAsset{Oid: "test/picture", Skey: strings.Repeat("a", 64), CoverWidth: 48, CoverHeight: 48}
	var v VideoAsset
	v.Video.Tkey, v.Video.Skey = "test/movie", strings.Repeat("b", 32)
	v.Poster.Oid, v.Poster.Skey = pic.Oid, pic.Skey
	if _, err := stageTexts([]ForwardItem{{Text: "two", Image: &pic}}); !errors.Is(err, ErrStage) {
		t.Fatal("mixed content accepted")
	}
	if _, err := c.SendStagedForward("789", 0, "", []ForwardItem{{Text: "1"}, {Text: "2", Name: "用户"}, {Image: &pic}, {Video: &v}}); err != nil {
		t.Fatal(err)
	}
	if len(written) != 4 || targets != 1 || checks != 4 {
		t.Fatal("incorrect number of actions")
	}
	if _, err := stageTexts([]ForwardItem{{Text: strings.Repeat("a", 1501)}}); !errors.Is(err, ErrForwardSize) {
		t.Fatal("oversize")
	}
}
