package engine

import (
	"encoding/json"
	"strings"
)

// Keep IDs inside the JSON string lossless for consumers which parse 64-bit IDs.
func forwardBody(obj map[string]any) string {
	if toInt(obj["aweType"]) != 13600 {
		return ""
	}
	return jsonNoEscape(obj)
}

// Android MessageBody.reference_info = 18. Field 1 is the direct parent;
// field 5 is the root and must not be used to resolve nested replies.
func (c *Client) messageReference(fields []ProtoField, obj map[string]any, self string) *Reference {
	ref := c.reference(obj, self)
	info := firstMsg(fields, 18)
	id := firstVarint(info, 1)
	if id == 0 {
		return ref
	}
	hint := firstStr(info, 2)
	if hint == "" {
		for _, field := range info {
			if field.Field == 2 {
				hint, _ = tryUtf8(field.VBytes)
				break
			}
		}
	}
	// f18.2 can be a JSON wrapper containing a second JSON string.
	if strings.HasPrefix(strings.TrimSpace(hint), "{") {
		var wrapper map[string]any
		decoder := json.NewDecoder(strings.NewReader(hint))
		decoder.UseNumber()
		if decoder.Decode(&wrapper) == nil {
			if inner := c.reference(wrapper, self); inner != nil {
				ref = inner
				hint = ""
			}
		}
	}
	if ref == nil {
		ref = &Reference{}
	}
	ref.ID = u64str(id)
	for _, f := range fields {
		if f.Field == 18 && f.Type == "message" && len(f.VBytes) > 0 && len(f.VBytes) <= maxMessagePB {
			ref.SnapshotPB = f.VBytes
			ref.SnapshotProto = fieldsToTree(f.VMsg)
			break
		}
	}
	if ref.Message.Text == "" {
		ref.Message.Text = hint
	}
	return ref
}
