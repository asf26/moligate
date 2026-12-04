# 图生视频接入修复（2026-11-10）

## 结论

图生视频**已打通**：上传图片 → 生成 → 下载 MP4 全链路实测通过（4 秒 768P，耗时约 2 分钟，产出 1.5 MB `video/mp4`）。

修复分两处，都在今天上线的版本里：

| 版本 | 修复 |
|---|---|
| **v0.3.33** | 请求体迁移到上游的新字段契约（旧的 `images`/`size`/`workflow_id` 等一律 400） |
| **v0.3.34** | 上传素材改为**由我方域名提供公网可读地址**（上游取素材不带鉴权，读不了自己的上传） |

## 两个根因（都验证过）

### 1. 字段契约变了 → 400 `VIDEO_REQUEST_INVALID`

上游现在只收 15 个顶层字段，实测对照：

| 我们原来发的 | 上游反应 |
|---|---|
| `images: [...]` | **400** |
| `input_reference` | **400** |
| `reference_videos` / `reference_audios` | **400** |
| `size` | **400** |
| `workflow_id` / `mode` | **400** |
| `prompt_enhance: true`（布尔） | **400**（要字符串 `"true"`） |

新契约下（`start_frame_url` / `image_url` / `guidances`）同样请求返回 **422**（只是选项非法），说明字段已被接受。

**改法**（`relay/channel/task/ctmoai/adaptor.go`）：请求由我方翻译后发出，不再原样转发——

- `seconds` → `duration`
- 首/尾帧模式 → `start_frame_url`（+ `end_frame_url`），与参考图互斥
- 单张参考图 → `image_url`
- 多图 / 图+视频+音频 → `guidances.image_reference` / `video_reference_base` / `audio_reference`（`type: UPLOADED`）
- `prompt_enhance` → 字符串；`size` / `workflow_id` / `mode` 不再发送

### 2. 上游自己的上传素材，上游生成时取不到 → 503 `VIDEO_UPSTREAM_UNAVAILABLE`

实测矩阵（同一提示词、同一模型）：

| 首帧素材 | 结果 |
|---|---|
| 不带图（文生视频） | **202 建任务** |
| 公网图片（gstatic） | **202 建任务** |
| 我们上传后返回的上游地址 | **503** ×5 次连续 |

补充证据：
- 该地址带鉴权可读（200，`image/png`，94 KB），但**匿名读返回 401 `API_KEY_REQUIRED`**；
- 换成 `image_url`、`guidances.image_reference`、`start_frame_url` 三种字段、两个域名（cdn./api.）**全部 503**；
- 直接传 `media_id` → 400。

即：上游存素材要鉴权，但它的生成服务取素材不带鉴权 —— 这是上游的缺陷（其文档说"上游会用它去取素材，不需要你额外处理"，实测不成立）。

**改法**（`controller/video_account_media.go` + `router/video-router.go`）：

- 上传接口改为 `POST /v1/videos/uploads`（旧 `/api/sd-media/upload` 已 404）；
- 上传成功后返回**我方公网地址** `https://moligate.com/v1/videos/media/<token>`；
- `<token>` = `账号ID.media_id.HMAC(账号密钥, media_id)`：免鉴权可读、不可枚举、换账号/改 media_id 即失效；24 小时后随上游素材一起过期；
- 该路由按需回源上游（带账号密钥流式转发，支持 Range）。

## 端到端实测（线上真实调用）

```
上传 → https://moligate.com/v1/videos/media/3.vidmedia_57f6…（匿名读取 200，image/png，94,600 字节）
提交 → task_Dyxpm5…  status=queued
轮询 → queued(0-88s) → in_progress(96-112s) → completed(120s)
下载 → https://moligate.com/v1/videos/task_Dyxpm5…/content  →  200 video/mp4，1,498 KB，ftyp isom ✓
```

扣费：`quota=253000`（= $0.506，¥3.6 上下），4 秒 × 0.115 USD/秒 × 分组倍率 1.1。

## 需要你确认的一件事（计费币种）

- 上游 `/v1/models` 返回：`unit_price: 0.115, currency: USD` → 我方按 **$0.115/秒** 计（4 秒 ≈ ¥3.6）；
- 你给的文档 §9 写的是 **0.115 元/秒**（4 秒 ≈ ¥0.46），差约 **7 倍**。

两者必有一个错。如果是人民币，我可以在后台给这三个模型设「网关计价」为 0.115 CNY/秒（或按你想要的价格），一小时就能生效；如果是美元，那现在就是对的。

## 其他

- 视频线路当前绑定分组 **`视频-H3`**（不是 all）：用户的 API 密钥必须选这个分组才能用视频模型（该分组已在「用户可用分组」里）。
- 遗留小项：任务刚开始轮询的前 24 秒会显示 `status=unknown`（上游详情接口此时不返回状态），不影响最终结果。

## 计费口径确认并落地（17:5x）

大王确认：**上游按人民币计费**，且平台口径是「1 美元额度 = 1 人民币额度」（`USDExchangeRate = 1`、`Price = 1`）。

- 三个模型已设为 **CNY 显式定价**（后台可改）：`768p = 0.115 元/秒`、`1080p = 0.1725`、`cf-2k = 0.1725`；
- 因为汇率是 1，**扣费金额与改造前完全一致**，只是币种标注从 USD 变成 CNY（后台、画布、报价都显示「元/秒」）；
- 实测：4 秒 768P 扣 **quota 230,000 = ¥0.46**（`视频-H3` 分组倍率 1），与文档 §9 的「768p × 4 秒 = 0.46 元」完全对齐。

## v0.3.35（已上线）

顺带修掉轮询早期的状态显示：任务刚创建时是 `NOT_START`，之前会返回 `status=unknown`（看着像坏了），现在映射为 `queued`。实测新任务从第一次轮询起就是 `queued → in_progress → completed`。

## 当前状态

| 项 | 值 |
|---|---|
| 线上版本 | **v0.3.35**（内外一致、healthy、0 错误） |
| 图生视频 | ✅ 端到端可用（上传→生成→下载 MP4） |
| 定价 | 768p ¥0.115/秒；1080p / cf-2k ¥0.1725/秒；× 分组倍率（视频-H3 = 1） |
| 分组 | 线路绑定 `视频-H3`，用户密钥需选该分组 |
