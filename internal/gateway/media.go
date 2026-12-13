package gateway

import (
	"gobot/internal/engine"
)

type mediaSender interface {
	PrepareVideo([]byte, []byte, int, int) (engine.VideoAsset, error)
}

func (g *Gateway) actionUploadVideo(in map[string]any) any {
	c, ok := g.eng.(mediaSender)
	if !ok {
		return errMsg(501, "网关缺少媒体上传能力")
	}
	raw, e := decodeB64(getStr(in, "data"))
	if e != nil {
		return errMsg(400, "媒体数据无效")
	}
	cover, e := decodeB64(getStr(in, "cover"))
	if e != nil {
		return errMsg(400, "封面无效")
	}
	asset, e := c.PrepareVideo(raw, cover, getIntV(in, "width"), getIntV(in, "height"))
	if e != nil {
		return errMsg(500, e.Error())
	}
	return okData(asset)
}
