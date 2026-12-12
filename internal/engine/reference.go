package engine

// Android MessageBody.reference_info = 18. Field 1 is the direct parent;
// field 5 is the root and must not be used to resolve nested replies.
func (c *Client) messageReference(fields []ProtoField, obj map[string]any, self string) *Reference {
	ref := c.reference(obj, self)
	info := firstMsg(fields, 18)
	id := firstVarint(info, 1)
	if id == 0 {
		return ref
	}
	if ref == nil {
		ref = &Reference{}
	}
	ref.ID = u64str(id)
	if ref.Message.Text == "" {
		// The generic decoder may classify a printable hint as a nested message.
		for _, field := range info {
			if field.Field != 2 {
				continue
			}
			if field.Type == "string" {
				ref.Message.Text = field.VStr
			} else if s, ok := tryUtf8(field.VBytes); ok {
				ref.Message.Text = s
			}
			break
		}
	}
	return ref
}
