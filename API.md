# jumpbyte-bot 网关 API

协议版本 **1**。

## 原生合并转发（实验性）

`POST /api/send_forward` 使用与 `send_text` 相同的鉴权与会话参数，返回一次发送的回执。

```json
{"conv_id":"123","title":"聊天记录","items":[{"nickname":"助手","text":"第一条"},{"text":"第二条"}]}
```

每项提供 `text` 或 `image`（已上传的 ImageAsset），可选 `nickname`。内嵌正文以登录账号为发送者，卡片内部使用本地生成的关联 ID，不可用于撤回单条记录。网关在提交前检查数量和大小，超过 200 条或 60 KiB 返回业务码 413。未知动作返回 404。超时不代表发送失败。

实现参考 [合并转发记录格式](https://github.com/TeamBreakerr/douyin-chat-export/blob/main/docs/merged-forward-records.md) 和 [ShareMergeContent](https://github.com/cxxsheng/TiktokSource/blob/main/com/ss/android/ugc/aweme/im/sdk/chat/model/ShareMergeContent.java)。已从 Android 客户端确认合并转发消息类型为 136，手机可能将内嵌文本替换为占位符，建议使用下方的自聊中转。

### 自聊中转

`POST /api/send_forward_staged` 使用 send_forward 的会话参数，每个 item 仅传 `text`、`image` 或 `video` 之一，可附 `nickname`，每次最多 20 条，每条含昵称最多 1500 字符。**会在当前登录账号自己的自聊中逐条发送并保留原文**。网关检查自聊会话和成员，逐条按真实 ID 回读校验，只把最终卡片提交给目标。422 表示中转失败、没有向目标提交，但自聊可能已有部分原文。超时或 500 不要自动重发。

get_conversations 按私信和群聊分别同步，count 为每种类型的上限（默认 20，最高 500）。其中包含可能存在的自聊。私信关系无法证明双方互关。

## 用户资料和消息扩展

`POST /api/get_message` 传入 conv_id、server_msg_id（均为十进制字符串或原会话 ID），可附 conv_short_id。按当前登录账号权限读取指定消息，成功返回 sender_id、原始 MessageBody 的 pb_base64 和 proto。不可读取时返回错误。引用事件中的 reference.snapshot_pb_base64 与 snapshot_proto 只表示引用字段自身，不能当作原消息使用。

自身头像从抖音资料读取，不使用登录接口的默认头像。引用的表情可从 `reference.emoji.url` 取得，聊天记录可从 `forward_json` 或 `reference.forward_json` 读取原始 JSON 字符串。引用快照只随当前消息投递一次。

`POST /api/get_user_info` 沿用动作鉴权。其他用户传 `{"sec_uid":"MS4…"}`，自身可传 `{"uid":"当前登录 UID"}`。成功时 data 包含 uid、sec_uid、nickname、remark 和 avatar，ID 均为字符串。remark 仅在平台返回时可用，头像也可能为空。

`POST /api/get_friends` 沿用动作鉴权。只查询登录账号自己的网页关注列表，参数 `{"offset":0}`。返回 data.friends（含 uid、sec_uid、nickname 和可用的 remark）、has_more、next_offset。只保留互关用户。网页会话失效、缺少关系字段或无法获取自身 sec_uid 时返回失败，不能视为空好友列表。

`message` 和 `message_self` 可携带 `server_msg_id`、`awe_type`、`reference`、`proto` 和 `pb_base64`。优先使用 MessageBody 的字段 18（ReferenceInfo）关联原消息 ID，兼容正文中的 refmsg_content。reference 含 user_id、sec_uid、nickname、message_id 及 text/image/video/emoji，原消息 ID 可能为空。proto 是当前消息体的字段树，pb_base64 是对应的原始字节。超过 256 KiB 或只有 JSON 片段时省略 PB。

- **收事件** —— WebSocket `ws://HOST:PORT/ws?access_token=令牌`，连上先一帧 `hello`，之后单向下推事件
- **原始帧** —— WebSocket `ws://HOST:PORT/oriws?access_token=令牌`，下推每一帧原始 protobuf（调试 / 逆向）
- **发消息 / 动作** —— HTTP `POST http://HOST:PORT/api/{动作}`
- **存活探测** —— HTTP `GET http://HOST:PORT/health`（免令牌）
- 默认地址 `127.0.0.1:9503`，令牌在 `bot.json`（首次启动自动生成）

下文示例统一用这两个变量：

```bash
BASE=http://127.0.0.1:9503
TOKEN=$(python -c "import json;print(json.load(open('bot.json'))['token'])")
```

---

## 通用约定

### 鉴权

HTTP 用请求头，WS 用 query（两者也都支持另一种）：

```
Authorization: Bearer <令牌>
?access_token=<令牌>
```

### 响应

```jsonc
{ "code": 0, "data": { … } }            // 成功
{ "code": 400, "msg": "text 不能为空" }  // 失败
```

判断成败看 `code`（鉴权失败例外，HTTP 401）。

| code | 含义 |
| --- | --- |
| `0` | 成功 |
| `400` | 参数不对 |
| `401` | 令牌无效 |
| `404` | 未知动作 / 路径 |
| `405` | 该动作只接受 POST |
| `500` | 执行失败（`msg` 里有原文） |

### 指定目标

发送类动作共用这几个字段：

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `conv_id` | 二选一 | 会话 ID，回消息时用事件里的这个值（私信或群聊都用它） |
| `to_uid` | 二选一 | 目标数字 uid，网关自动拼**私信**会话 |
| `conv_short_id` | 否 | 已知就带上（回复 / 撤回更稳） |
| `account` | 否 | 单账号可省略 |

`conv_id` 两种形态：**私信** `0:1:{较小uid}:{较大uid}`（两 uid 按数值排序）；**群聊** 是纯数字群号
（如 `7681236801654178341`，来自群消息事件或 `get_conversations`）。发送类动作对两者一视同仁，
网关按 `conv_id` 形态自动判定单聊/群聊——回群消息直接把事件里的群 `conv_id` 传回即可。

### 发送类动作的返回

```jsonc
{
  "code": 0,
  "data": {
    "client_msg_id": "3f2a…",
    "server_msg_id": "7678690025631237690",
    "prev_msg_id": "",
    "conv_id": "0:1:1234:5678",
    "conversation_short_id": "",
    "self_uid": "1234"
  }
}
```

---

## 动作

### `get_accounts`

无参数。

```bash
curl -s -X POST $BASE/api/get_accounts -H "Authorization: Bearer $TOKEN"
```

```jsonc
{ "code": 0, "data": [
  { "account": "main", "name": "主号", "uid": "1234",
    "state": "online",   // offline / connecting / online / invalid / disabled
    "message": "online", "online_since": 1787735984 }
] }
```

### `send_text`

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `text` | ✅ | 消息内容 |

```bash
curl -s -X POST $BASE/api/send_text -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"conv_id":"0:1:1234:5678","text":"你好"}'

curl -s -X POST $BASE/api/send_text -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"to_uid":"5678","text":"你好"}'
```

### `upload_image`

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `data` | ✅ | 图片 base64，可带 `data:image/png;base64,` 前缀 |

```bash
curl -s -X POST $BASE/api/upload_image -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d "{\"data\":\"$(base64 -w0 ./photo.jpg)\"}"
```

```jsonc
{ "code": 0, "data": {
  "oid": "…", "skey": "…", "md5": "…",
  "data_size": 123456, "cover_width": 800, "cover_height": 600
} }
```

### `send_image`

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `image` | ✅ | `upload_image` 返回的整个 `data` 对象（至少含 `oid`/`skey`） |

```bash
IMG=$(curl -s -X POST $BASE/api/upload_image -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d "{\"data\":\"$(base64 -w0 ./photo.jpg)\"}" \
  | python -c "import sys,json;print(json.dumps(json.load(sys.stdin)['data']))")

curl -s -X POST $BASE/api/send_image -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d "{\"conv_id\":\"0:1:1234:5678\",\"image\":$IMG}"
```

### `upload_video`

参数与 `send_video` 的媒体参数相同，无需会话参数。网关需要 PATH 中的 FFmpeg 做 MP4 CENC 封装。返回的 `data` 是完整视频对象，作为 `items[i].video` 传给 `send_forward_staged`。图片同理传 `upload_image` 的结果。仅上传不会发送消息。请勿记录或公开含媒体密钥的响应。可从 `/health` 中的 `features` 检查 `forward_media`。

### `send_video`

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `data` | ✅ | 视频 base64 |
| `cover` | ✅ | 封面图 base64 |
| `width` / `height` | 否 | 视频宽高，不传用封面尺寸兜底 |

```bash
curl -s -X POST $BASE/api/send_video -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d "{
    \"conv_id\":\"0:1:1234:5678\",
    \"data\":\"$(base64 -w0 video.mp4)\",
    \"cover\":\"$(base64 -w0 cover.jpg)\",
    \"width\":720, \"height\":1280
  }"
```

### `send_emoji`

| 字段 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- |
| `url`（或 `uri`） | ✅ | | 表情图地址 |
| `display_name` | 否 | 空 | 展示名，如 `[微笑]` |
| `width` / `height` | 否 | `100` | 宽 / 高 |
| `image_type` | 否 | `png` | 图片类型 |
| `package_id` | 否 | `0` | 表情包 ID |

```bash
curl -s -X POST $BASE/api/send_emoji -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{
    "conv_id":"0:1:1234:5678",
    "url":"https://.../emoji.png",
    "display_name":"[微笑]"
  }'
```

### `send_reply`

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `text` | ✅ | 回复正文 |
| `refmsg_uid` | ✅ | 被回复者数字 uid（取事件里的 `sender_id`） |
| `refmsg_sec_uid` | 否 | 被回复者 sec_uid（取事件里的 `sender_sec_uid`） |
| `nickname` | 否 | 被回复者昵称 |
| `refmsg_text` | 否 | 被回复消息的原文 |

```bash
curl -s -X POST $BASE/api/send_reply -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{
    "conv_id":"0:1:1234:5678", "text":"收到",
    "refmsg_uid":"5678", "refmsg_sec_uid":"MS4wLjAB…", "nickname":"张三",
    "refmsg_text":"在吗"
  }'
```

### `recall`

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `conv_id`（或 `to_uid`） | ✅ | 会话 |
| `server_msg_id` | ✅ | 发送返回里的 `server_msg_id` |
| `conv_short_id` | 否 | 已知带上更稳 |

```bash
curl -s -X POST $BASE/api/recall -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{
    "conv_id":"0:1:1234:5678", "server_msg_id":"7678690025631237690"
  }'
```

返回 `{"code":0,"data":{"ok":true,"conv_id":"…"}}`。

### `get_video_url` —— 取视频播放地址

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `tkey` | ✅ | 视频消息里的 `video.tkey` |
| `skey` | ⭕ | 视频消息里的 `video.skey`；给了就一并回本地解密 `play_url` |

```bash
curl -s -X POST $BASE/api/get_video_url -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"tkey":"tos-cn-o-00061/…","skey":"051d…"}'
```

```jsonc
{ "code": 0, "data": {
  "main_url": "https://…douyinvod.com/…", "backup_url": "https://…",
  "expire_time": 1787908673,
  "play_url": "http://127.0.0.1:9503/video?tkey=…&skey=…"   // 拿来即播的明文 MP4（需传 skey）
} }
```

> `main_url`/`backup_url` 指向的视频流仍是 CENC 加密（`cenc-aes-ctr`，key = `video.skey`）。
> `play_url` 是本地解密代理：打开即得明文可播 MP4，无需自己解密。

### `get_conversations` —— 会话列表（群 + 私信）

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `count` | 否 | 拉取条数，默认 20 |

```bash
curl -s -X POST $BASE/api/get_conversations -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"count":50}'
```

```jsonc
{ "code": 0, "data": { "count": 4, "conversations": [
  {
    "conv_id": "7681236801654178341",   // 群号；直接拿去 send_text 就是群发言
    "is_group": true, "conv_type": 2,   // conv_type: 1 私信 / 2 群聊
    "conv_short_id": "7681236801654178341",
    "avatar": "http://p3-aweme-im-img.byteimg.com/…",
    "owner_uid": "3916922778814715",
    "last_msg_time": 1788427512,
    "members": [
      { "uid": "2119508107991872", "sec_uid": "MS4wLjAB…", "role": 0 },
      { "uid": "3916922778814715", "sec_uid": "MS4wLjAB…", "role": 1 }
    ]
  }
] } }
```

### `GET /video` —— 视频解密代理

免令牌（`<video src>` 带不了 header）。用 `tkey` 换 CDN 地址、下载 CENC MP4、用 `skey`
解密（AES-128-CTR 子样本），出明文可播 MP4；支持 Range，播放器可拖动进度。

```
GET /video?tkey=<video.tkey>&skey=<video.skey>
```

事件里的 `video.play_url` 已拼好此链接，直接丢给 `<video>` 或 ffplay 即可。
下载地址由服务端用 `tkey` 换得（非调用方任意 URL），无 SSRF 面。

### `GET /health`

免令牌。

```bash
curl -s $BASE/health
```

```jsonc
{ "code": 0, "data": { "protocol": 1, "bots": 1, "accounts": [ … ] } }
```

---

## 事件（WebSocket）

连上 `ws://HOST:PORT/ws?access_token=令牌`，先收到 `hello`，之后是事件流。
上行只认 `{"type":"ping"}`（回 `{"type":"pong"}`）。

### `hello`

```jsonc
{ "type": "hello", "protocol": 1, "accounts": [ … ] }
```

### `message`

```jsonc
{ "type": "message", "id": "8e3f…", "time": 1787735984,
  "account": "main", "self_uid": "1234",
  "conv_id": "0:1:1234:5678",       // 群聊时是纯数字群号
  "is_group": false,                // true=群聊；回消息把上面的 conv_id 传回即可
  "sender_id": "5678",
  "sender_sec_uid": "MS4wLjAB…",
  "text": "在吗",
  "image": {                        // 仅图片消息才有
    "oid": "tos-cn-o-00061/…",
    "skey": "…", "md5": "…",
    "data_size": 73119, "cover_width": 600, "cover_height": 600,
    "url":  "https://…",                            // 主 url（origin 优先，加密原图）
    "link": "http://127.0.0.1:9503/img?u=…&k=…",    // 主图解密链接，打开即正常图片
    "origin_url_list": ["…"], "large_url_list": ["…"],
    "medium_url_list": ["…"], "thumb_url_list": ["…"],
    "links": {                                       // 各档拿来即用的解密代理链接
      "origin": "http://…/img?u=…&k=…", "large": "…", "medium": "…", "thumb": "…"
    }
  } }
```

拿 `conv_id` 调 `send_text` 就是回复，调 `send_reply` 就是引用回复。

**语音消息**带 `voice`，包含毫秒时长 `duration`、`voice_wave`、`md5` 和 `resource_url`。下载地址 `resource_url.url_list` 可能为空或过期。`POST /api/send_voice` 使用 `send_text` 相同的会话参数和原样返回的 `voice` 对象，仅能复用仍有效的抖音语音资源。缺少资源、时长、MD5 或播放地址会拒绝发送。普通文件不能直接上传为语音，适配器对本地音频与合并转发使用波形视频。

**视频消息**带 `video`（无 `image`）：

```jsonc
"video": {
  "tkey": "tos-cn-o-00061/…",      // 视频 key，换播放地址用（见 get_video_url）
  "skey": "…",                     // 视频流解密 key（CENC AES-128-CTR）
  "md5": "…",
  "width": 720, "height": 1280,
  "check_pics": ["tos-cn-o-0812/…"],
  "play_url": "http://127.0.0.1:9503/video?tkey=…&skey=…",  // 拿来即播的明文 MP4
  "poster": { … }                  // 封面图，结构同 image（带 links 解密链接）
}
```

**表情消息**带 `emoji`（无 `image`/`video`；`text` 为表情名）：

```jsonc
"emoji": {
  "display_name": "续火花",         // 表情名（也作 text 占位）
  "image_type": "png", "width": 100, "height": 100,
  "url": "https://p3-sign.douyinpic.com/obj/im-resource/…",  // 明文图，直接可显示（不用解密）
  "sticker_id": "…"
}
```

私信、群聊、图片 / 视频 / 表情消息走同一套 `message` 事件，只是多带对应子对象；群聊额外 `is_group:true`。

### `connect` / `disconnect`

```jsonc
{ "type": "connect",    "id":"…","time":…,"account": "main", "self_uid": "1234", "reason": "online" }
{ "type": "disconnect", "id":"…","time":…,"account": "main", "self_uid": "1234", "reason": "NETWORK" }
```

`reason`：`online` / `disconnect` / `stop` / `NETWORK`。

---

## 原始帧调试（`/oriws`）

连上 `ws://HOST:PORT/oriws?access_token=令牌`，先收到 `{"type":"hello","channel":"raw"}`，
之后每收到一帧下推其原始 protobuf，用于对照抓包分析尚未支持的消息类型。

```jsonc
{
  "type": "raw",
  "time": 1787735984,
  "len": 711,
  "b64": "CNiJ2ZMT…",
  "fields": [
    { "f": 1, "t": "varint",  "v": "100" },
    { "f": 8, "t": "message", "v": [
      { "f": 100, "t": "message", "v": [
        { "f": 4, "t": "string", "v": "{\"aweType\":700,…}" }
      ] }
    ] }
  ]
}
```

`t` 取值：`varint`（`v` 是十进制字符串）/ `string` / `message`（`v` 是子树）/ `bytes`（`v` 是 base64）。

---

## 回声 bot

```bash
BASE=http://127.0.0.1:9503
TOKEN=$(python -c "import json;print(json.load(open('bot.json'))['token'])")

websocat "ws://127.0.0.1:9503/ws?access_token=$TOKEN" | while read -r line; do
  type=$(echo "$line" | python -c "import sys,json;print(json.load(sys.stdin).get('type',''))")
  [ "$type" = "message" ] || continue
  conv=$(echo "$line" | python -c "import sys,json;print(json.load(sys.stdin)['conv_id'])")
  text=$(echo "$line" | python -c "import sys,json;print(json.load(sys.stdin)['text'])")
  curl -s -X POST $BASE/api/send_text -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" -d "{\"conv_id\":\"$conv\",\"text\":\"你说的是：$text\"}"
done
```

---

`message_self`（自己发的消息）默认不推，在 `bot.json` 开 `emit_self` 后以 `message_self` 事件下推。

未实现：`send_card` / `send_action_card`、点赞。
