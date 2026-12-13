package engine

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type VoiceAsset struct {
	Resource struct {
		URI  string   `json:"uri"`
		URLs []string `json:"url_list,omitempty"`
	} `json:"resource_url"`
	Duration int    `json:"duration"`
	Md5      string `json:"md5"`
	Wave     []int  `json:"voice_wave"`
}

func mediaMD5(data []byte) string { return fmt.Sprintf("%x", md5.Sum(data)) }
func sealImage(data []byte) ([]byte, string, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, "", err
	}
	iv := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(iv); err != nil {
		return nil, "", err
	}
	return gcm.Seal(iv, iv, data, nil), hex.EncodeToString(key), nil
}

// MP4 的 CENC 封装需要可寻址的输出。仅在独立临时目录处理本次输入。
func sealMP4(data []byte) ([]byte, string, error) {
	if len(data) < 12 || string(data[4:8]) != "ftyp" {
		return nil, "", errors.New("视频需要 MP4")
	}
	dir, err := os.MkdirTemp("", "jumpbyte-mp4-")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(dir)
	key := make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		return nil, "", err
	}
	skey := hex.EncodeToString(key[:16])
	in, out := filepath.Join(dir, "in.mp4"), filepath.Join(dir, "out.mp4")
	if err = os.WriteFile(in, data, 0600); err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-loglevel", "error", "-protocol_whitelist", "file", "-f", "mov", "-i", in, "-map", "0:v:0", "-map", "0:a:0?", "-map_metadata", "-1", "-c", "copy", "-encryption_scheme", "cenc-aes-ctr", "-encryption_key", skey, "-encryption_kid", hex.EncodeToString(key[16:]), out)
	if cmd.Run() != nil {
		return nil, "", errors.New("视频 CENC 封装失败，请检查网关 ffmpeg 与 MP4 编码")
	}
	blob, err := os.ReadFile(out)
	if err != nil || !bytes.Contains(blob, []byte("encv")) {
		return nil, "", errors.New("未生成加密视频")
	}
	return blob, skey, nil
}

func (c *Client) PrepareVideo(data, cover []byte, w, h int) (VideoAsset, error) {
	var v VideoAsset
	if c.CkUid == "" {
		return v, errors.New("账号尚未初始化")
	}
	if len(cover) == 0 || len(data) == 0 {
		return v, errors.New("缺少视频或封面")
	}
	enc, key, err := sealMP4(data)
	if err != nil {
		return v, err
	}
	poster, err := c.UploadImage(cover)
	if err != nil {
		return v, errors.New("视频封面上传失败")
	}
	cr, err := c.getUploadConfig()
	if err != nil {
		return v, errors.New("无法初始化视频上传")
	}
	uri, vid, _, err := c.uploadVideo(cr, enc)
	if err != nil {
		return v, errors.New("视频分片上传或提交失败")
	}
	v.Video.Tkey, v.Video.Skey, v.Video.Md5, v.Video.Vid = uri, key, mediaMD5(data), vid
	v.Poster.Oid, v.Poster.Skey, v.Poster.Md5 = poster.Oid, poster.Skey, poster.Md5
	if w <= 0 || h <= 0 {
		w, h = poster.CoverWidth, poster.CoverHeight
	}
	v.Width, v.Height = w, h
	v.CheckPics = []string{}
	if pic := c.uploadCheckPic(cr, cover); pic != "" {
		v.CheckPics = append(v.CheckPics, pic)
	}
	return v, nil
}
