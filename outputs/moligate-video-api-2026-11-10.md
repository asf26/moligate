# 魔力门（Moligate）视频 API 接入指南

> 面向：下游调用方 / AI Agent
> 版本：2026-11-10（对应网关 v0.3.35）
> 适用：图生视频（首帧 / 首尾帧 / 参考图）、文生视频、任务查询与下载

---

## 0. 先看这里：5 分钟跑通

```bash
export BASE='https://moligate.com'
export KEY='sk-你的密钥'          # 控制台创建，分组必须选「视频-H3」

# 1) 看有哪些模型（顺便能拿到余额）
curl -s "$BASE/api/video-creation/catalog" -H "Authorization: Bearer $KEY"

# 2) 上传一张起始图（得到可用的图片地址）
curl -s -X POST "$BASE/api/sd-media/upload" \
  -H "Authorization: Bearer $KEY" \
  -F "type=images" -F "file=@./first.png"
# => {"url":"https://moligate.com/v1/videos/media/…","images":["https://moligate.com/v1/videos/media/…"], …}

# 3) 建任务（首帧 → 视频）
curl -s -X POST "$BASE/v1/videos" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{
    "model":"minimax-h3-original-768p",
    "prompt":"从首帧自然开始：人物缓缓抬头，镜头缓慢推近，电影级光影，无文字",
    "seconds":4,
    "aspect_ratio":"9:16",
    "input_reference":"<第 2 步返回的 url>"
  }'
# => {"id":"task_…","task_id":"task_…","status":"queued", …}

# 4) 轮询（建议 8–10 秒一次）
curl -s "$BASE/v1/videos/<task_id>" -H "Authorization: Bearer $KEY"

# 5) 完成后下载（必须带鉴权）
curl -L "$BASE/v1/videos/<task_id>/content" -H "Authorization: Bearer $KEY" -o out.mp4
```

**如果只记一句话**：`POST /v1/videos` 建任务 → `GET /v1/videos/{task_id}` 轮询 → `GET /v1/videos/{task_id}/content` 下载；图片先过 `POST /api/sd-media/upload`。

---

## 1. 基础信息

| 项 | 值 |
|---|---|
| Base URL | `https://moligate.com`（备用域名 `https://api.gavinhub.online`，两者等价） |
| 鉴权 | `Authorization: Bearer sk-…`（API 密钥） |
| 内容类型 | 建任务 `application/json`；上传 `multipart/form-data` |
| 密钥分组 | **必须是 `视频-H3`**，否则视频模型不可见、调用报 403 |
| 协议 | 仅 HTTPS |

> 所有 `GET/POST /v1/videos*` 都需要 `Authorization`；唯一例外是上传返回的素材地址（`/v1/videos/media/…`）可匿名读取——那是给上游取图用的，你不需要关心。

---

## 2. 模型目录：`GET /api/video-creation/catalog`

返回当前密钥可见的模型（按密钥分组过滤）和余额。

```json
{
  "balance_quota": 308976783,
  "data": [
    {
      "id": "minimax-h3-original-768p",
      "display_name": "MiniMax H3 原版 768P",
      "group": "minimax-h3",
      "available": true,
      "supported_endpoint_types": ["openai-video"],
      "resolution": "768p",
      "durations_seconds": [4,5,6,7,8,9,10,11,12,13,14,15],
      "ratios": ["16:9","9:16","1:1","2:3","3:2","3:4","4:3","21:9"],
      "sizes": ["1376x768","768x1376", "…"],
      "max_images": 9,
      "max_videos": 3,
      "max_audios": 3,
      "max_video_duration_seconds": -1,
      "supports_first_last_frame": true,
      "pricing": { "mode": "per_second", "amount": 0.115, "currency": "CNY" },
      "group_ratio": 1
    }
  ]
}
```

要点：

- `durations_seconds` 是**唯一合法的秒数集合**，不在其中会 400。
- `pricing.amount` 是**每秒单价（人民币）**，最终扣费 = `amount × 秒数 × group_ratio`。
- `max_images` / `max_videos` / `max_audios`：`-1` 表示不限，`0` 表示不支持。
- `sizes` 仅供参考，**不要自己传 `size`**（见 §4.6）。

当前可用模型（以接口实时返回为准）：

| 模型 ID | 分辨率 | 单价（元/秒） | 首尾帧 | 参考图/视频/音频 |
|---|---|---|---|---|
| `minimax-h3-original-768p` | 768P | 0.115 | 支持 | 9 / 3 / 3 |
| `minimax-h3-original-1080p` | 1080P | 0.1725 | 支持 | 9 / 3 / 3 |
| `minimax-h3-original-cf-2k` | 2K | 0.1725 | 支持（必须带图） | 9 / 3 / 3 |

---

## 3. 素材上传：`POST /api/sd-media/upload`

本地图片/视频/音频先上传，拿到稳定地址再建任务。

```bash
curl -X POST "$BASE/api/sd-media/upload" \
  -H "Authorization: Bearer $KEY" \
  -F "type=images" \
  -F "file=@./person.jpg"
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `type` | string | 是 | `images` / `videos` / `audios` |
| `file` | file | 是 | 单文件（一次一个） |

**返回**（原样透传 + 我方补齐）：

```json
{
  "url": "https://moligate.com/v1/videos/media/3.vidmedia_xxx.<签名>",
  "images": ["https://moligate.com/v1/videos/media/3.vidmedia_xxx.<签名>"],
  "media_id": "vidmedia_xxx",
  "type": "UPLOADED",
  "expires_at": "2026-11-11T09:41:49Z"
}
```

- 用返回的 `url`（或 `images[0]`）填到建任务的 `input_reference` / `images` 里；
- 这个地址**匿名可读**（专供生成服务取图），**24 小时后过期** —— 上传后请尽快建任务；
- 体积上限：图片 10 MB、视频 50 MB、音频 30 MB。

---

## 4. 建任务：`POST /v1/videos`

### 4.1 字段总表

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `model` | string | ✅ | 取目录里的 `id` |
| `prompt` | string | ✅ | 提示词（**必填**，即使带图也要写） |
| `seconds` | int 或 string | ✅ | 时长（秒），必须在模型 `durations_seconds` 内 |
| `aspect_ratio` | string | ✅ | 画面比例，必须在模型 `ratios` 内 |
| `input_reference` | string | 二选一 | **单张图**（首帧或参考图，取决于是否带 `workflow_id`） |
| `images` | string[] | 二选一 | 图片数组：1 张=单参考；≥2 张=多参考；配合 `workflow_id` 时为「首帧+尾帧」 |
| `workflow_id` | string | 否 | 传 `fl2v` 表示走**首帧/首尾帧**工作流 |
| `mode` | string | 否 | `first_last_frame`，等价于 `workflow_id: fl2v` |
| `reference_videos` | string[] | 否 | 参考视频（≤3），**必须同时有图** |
| `reference_audios` | string[] | 否 | 参考音频（≤3），**必须同时有图** |
| `duration` | int | 否 | `seconds` 的别名，二选一即可 |
| `prompt_enhance` | bool | 否 | 提示词增强开关（默认由服务端决定） |
| `metadata` | object | 否 | 透传字段（不能覆盖上面这些） |

### 4.2 三种图片用法（关键）

| 你的意图 | 怎么传 |
|---|---|
| **视频从这张图开始**（首帧） | `workflow_id: "fl2v"` + `input_reference: "<图>"`（或 `images: ["<图>"]`） |
| **从 A 图过渡到 B 图**（首尾帧） | `workflow_id: "fl2v"` + `images: ["<首帧>","<尾帧>"]`（顺序有意义） |
| **生成内容像这张图**（参考，不是首帧） | 只传 `input_reference`（不带 `workflow_id`）或 `images`（多张） |

⚠️ 判断原则：**「从它开始」一定要带 `workflow_id: "fl2v"`**；不带就是「参考图」语义，出来的视频不会从这张图起步。

### 4.3 示例：首帧生视频

```json
{
  "model": "minimax-h3-original-768p",
  "prompt": "从首帧自然开始：人物缓缓转身看向镜头，镜头缓慢推近，电影级光影，无文字",
  "seconds": 4,
  "aspect_ratio": "9:16",
  "workflow_id": "fl2v",
  "input_reference": "https://moligate.com/v1/videos/media/…"
}
```

### 4.4 示例：首帧 + 尾帧

```json
{
  "model": "minimax-h3-original-768p",
  "prompt": "从首帧平滑过渡到尾帧，人物转身走向门外，光线渐暗",
  "seconds": 5,
  "aspect_ratio": "16:9",
  "workflow_id": "fl2v",
  "images": ["https://…/first.jpg", "https://…/last.jpg"]
}
```

### 4.5 示例：参考图（固定人物外观）

```json
{
  "model": "minimax-h3-original-768p",
  "prompt": "参考图中的人物在海边缓步行走，镜头缓慢跟随",
  "seconds": 6,
  "aspect_ratio": "9:16",
  "images": ["https://…/person.jpg", "https://…/clothes.jpg"]
}
```

### 4.6 不要传的字段

| 别传 | 原因 |
|---|---|
| `size` | 已废弃，传了会被忽略（分辨率由模型固定） |
| `image`（单数字段） | 未使用，请用 `input_reference` |
| `resolution` / `quality` / `watermark` 等 | 不在契约内 |

### 4.7 响应

```json
{
  "id": "task_BfZbMciCe3N8xf4peD0zNx7kPZBQxlNS",
  "task_id": "task_BfZbMciCe3N8xf4peD0zNx7kPZBQxlNS",
  "object": "video",
  "model": "minimax-h3-original-768p",
  "status": "queued",
  "progress": 0,
  "created_at": 1794306860
}
```

拿到 `task_id` 后就进入轮询。

---

## 5. 查询任务：`GET /v1/videos/{task_id}`

```json
{
  "id": "task_…",
  "task_id": "task_…",
  "object": "video",
  "model": "minimax-h3-original-768p",
  "status": "completed",
  "progress": 0,
  "created_at": 1794306860,
  "completed_at": 1794306980,
  "metadata": { "url": "https://moligate.com/v1/videos/task_…/content" }
}
```

**状态机**：`queued` → `in_progress` → `completed` / `failed`

- 建议轮询间隔 8–10 秒；4–6 秒的片子一般 1–3 分钟完成，长片更久；
- `failed` 时 `error.message` 有原因（如素材取不到、上游繁忙）；
- 任务刚创建时状态就是 `queued`，不会是「未知」。

---

## 6. 下载成片：`GET /v1/videos/{task_id}/content`

```bash
curl -L "$BASE/v1/videos/<task_id>/content" \
  -H "Authorization: Bearer $KEY" --output out.mp4
```

- 返回 `video/mp4`，支持 Range；
- **必须带 `Authorization`**；
- 未完成时下载会失败，请先确认 `status=completed`。

---

## 7. 计费

- **按秒计费**：`费用 = 单价 × seconds × 分组倍率`，人民币；
- 当前：768P **0.115 元/秒**、1080P / CF-2K **0.1725 元/秒**（`视频-H3` 分组倍率 1）；
- 例：768P × 4 秒 = **0.46 元**；
- 余额查 `GET /api/video-creation/catalog` 的 `balance_quota`（500000 额度 = 1 元）；
- 任务失败不收费。

---

## 8. 错误码

| HTTP | `code` | 含义 / 处理 |
|---|---|---|
| 400 | `invalid_seconds` | 秒数不在模型允许范围 → 按 `durations_seconds` 修正 |
| 400 | `invalid_aspect_ratio` | 缺比例或比例不支持 → 按 `ratios` 修正 |
| 400 | `invalid_model` | 模型不存在/未授权 → 重新拉目录，确认密钥分组 |
| 400 | `invalid_request` | 缺 prompt、字段类型不对 |
| 400 | `invalid_reference` | 素材超限（图片 >9 等）、或只有视频/音频没有图 |
| 400 | `invalid_mode` | 该模型不支持首尾帧，却传了 `workflow_id` |
| 400 | `task_not_exist` | 任务 ID 不存在 |
| 401 | `API_KEY_REQUIRED` / 鉴权失败 | 缺少或错误的 `Authorization` |
| 403 | 分组无权限 | 密钥分组不是 `视频-H3`（`视频-H3` 需在用户可用分组中） |
| 429 | 限流 | 降低频率重试 |
| 503 | `fail_to_fetch_task` / `VIDEO_UPSTREAM_UNAVAILABLE` | 上游繁忙，稍后重试（**同一次请求换个新的 `Idempotency-Key` 再试**） |

---

## 9. 给 Agent 的接入步骤（照做即可）

```
1. GET  /api/video-creation/catalog           → 选 model；读 durations_seconds / ratios / max_*
2. 若素材在本地：POST /api/sd-media/upload（type=images）→ 取 images[0]
3. POST /v1/videos                            → 记录 task_id
   · 想「从这张图开始」必须带 workflow_id="fl2v"
   · prompt 必填；seconds 与 aspect_ratio 必须来自目录
4. 循环：GET /v1/videos/{task_id}，间隔 8–10s，最多 20 分钟
   · queued / in_progress → 继续
   · completed → 下一步
   · failed → 读 error.message，不要盲目重试同一个任务
5. GET /v1/videos/{task_id}/content           → 保存 MP4（带 Authorization）
```

**幂等与重试**：

- 可以带 `Idempotency-Key: <你生成的唯一串>`（1–128 位可见 ASCII），网关会**原样透传**给上游；
- ⚠️ **但上游当前并不按它去重**：实测同一个 key、同一个请求体连发两次，会生成**两个任务、扣两次费**；
- 所以：**一个逻辑任务只发一次**。遇到超时/网络错误，先查你的任务记录再决定是否重发；不要做无脑自动重试。

**并行度**：单任务从建到完成通常 1–3 分钟；批量生成请控制并发（建议 ≤3），429 时退避。

---

## 10. 常见踩坑

1. **把参考图当首帧用**：没带 `workflow_id: "fl2v"` 就只有「参考」语义，成片不会从那张图开始。
2. **`prompt` 留空**：即使带图也必须给提示词，否则上游直接报错。
3. **用了别的网关的字段**（`image_url` / `start_frame_url` / `guidances` / `size` / `resolution`）：魔力门不收这些，请用本文档的字段。
4. **素材没上传就用本地路径**：必须先上传拿 URL，或使用公网可访问的图片直链（建议 https）。
5. **下载不带 Authorization**：`/content` 需要密钥。
6. **密钥分组选错**：不是 `视频-H3` 就看不到视频模型。
7. **对建任务做自动重试**：上游不按 `Idempotency-Key` 去重（见 §9），重发会重复建任务并重复扣费。
8. **`prompt` 留空**：网关会直接 400 `invalid_request / prompt is required`，不会进入上游。

---

## 附：最小可用 Python 客户端

```python
import requests, time

BASE = "https://moligate.com"
KEY = "sk-..."
H = {"Authorization": f"Bearer {KEY}"}

def wait(task_id, timeout=1200, interval=9):
    deadline = time.time() + timeout
    while time.time() < deadline:
        r = requests.get(f"{BASE}/v1/videos/{task_id}", headers=H, timeout=30).json()
        if r.get("status") in ("completed", "failed"):
            return r
        time.sleep(interval)
    raise TimeoutError(task_id)

def image_to_video(image_url, prompt, model="minimax-h3-original-768p", seconds=4, ratio="9:16"):
    body = {
        "model": model, "prompt": prompt, "seconds": seconds,
        "aspect_ratio": ratio, "workflow_id": "fl2v",
        "input_reference": image_url,
    }
    r = requests.post(f"{BASE}/v1/videos", headers={**H, "Idempotency-Key": f"i2v-{int(time.time()*1000)}"},
                      json=body, timeout=60).json()
    task = wait(r["task_id"])
    if task["status"] != "completed":
        raise RuntimeError(task.get("error"))
    mp4 = requests.get(f"{BASE}/v1/videos/{r['task_id']}/content", headers=H, timeout=300).content
    open("out.mp4", "wb").write(mp4)
    return task
```

```python
def upload(path, kind="images"):
    with open(path, "rb") as f:
        r = requests.post(f"{BASE}/api/sd-media/upload", headers=H,
                          files={"file": f}, data={"type": kind}, timeout=120).json()
    return r["images"][0]
```
