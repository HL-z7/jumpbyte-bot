package engine

import "testing"

func TestPrivateAndGroupPages(t *testing.T) {
	const personal = "0:1:12345678901234:9876543210123456789"
	var requests int
	got, err := listConvPages(100, func(kind, cursor, limit uint64) ([]byte, error) {
		requests++
		if limit > 50 || requests > 3 {
			t.Fatal("unbounded pagination")
		}
		row := func(id string) []byte {
			return encodeLenDelim(1, concat(encodeLenDelimS(1, id), encodeFieldVarint(3, kind)))
		}
		var page []byte
		switch {
		case kind == 1 && cursor == 0:
			page = concat(row(personal), encodeFieldVarint(2, 1), encodeFieldVarint(3, 9999999999999999999))
		case kind == 1 && cursor == 9999999999999999999:
			page = concat(row(personal), row("0:1:2:3"), encodeFieldVarint(2, 1), encodeFieldVarint(3, cursor))
		case kind == 2 && cursor == 0:
			page = row("123456")
		default:
			t.Fatal("wrong cursor")
		}
		return encodeLenDelim(6, encodeLenDelim(2006, page)), nil
	})
	if err != nil || requests != 3 || len(got) != 3 || got[0].ConvID != personal || got[1].IsGroup || !got[2].IsGroup {
		t.Fatal(err, got)
	}
}
