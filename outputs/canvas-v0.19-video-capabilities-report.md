# 画布 v0.19.0 升级 + 视频创作台按模型能力联动

两个提交，均已通过全部检查，**尚未发布**。

| 提交 | 说明 |
| --- | --- |
| `7f90a327d` | `chore(canvas): upgrade vendored infinite-canvas to v0.19.0` |
| `d47104195` | `feat(video): drive the video workspace from model capabilities` |

---

## 一、画布升级到 v0.19.0

`web/infinite-canvas` 是 `basketikun/infinite-canvas` 的 vendored fork，本地改了 72 处（还删过 5 个上游文件）。用**三方合并**升级（base = 上游 v0.18.0，theirs = v0.19.0），只有 6 个 hunk 冲突，其余自动合并。

**v0.19.0 带来**：画布图片 / 元素列表 / 节点参考栏 / 资产卡片 / 生图历史改用 WebP 缩略图；生图请求加 10 分钟超时；连线按视口裁剪渲染；拖拽节点合并到同一帧计算；新增 ZCode 插件。

**冲突解法**：i18n 保留本地多行排版并补入上游新键 `imageTimeout`；`pages/assets` 保留我们精简过的 import、接收新的缩略图订阅；`image-storage` 保留删掉的 `withLocalProxy`、接收 `createImageThumbnail`；`project.tsx` 取上游视口裁剪实现。

**收尾**：版本号 4 处（`VERSION` / `package.json` / `env.ts` 与 `plugin-runtime.ts` 的回退值 / `vite.config.ts`）+ `package-lock.json` 根版本；补 vendored `CHANGELOG.md`（画布内「版本更新」弹窗离线读它，顺带让「有新版本」不再误报）；上游 `bun:test` 的缩略图测试移植成 vitest；新增 `npm run test:canvas` 让子应用测试第一次能被跑起来。

未采纳上游新增的 `"test": "bun test"`（本仓库子应用用 vitest，本机也没有 bun）。

---

## 二、视频创作台改为按模型能力联动

### 上游两套接入契约（差异是实质性的）

| | MiniMax H3 | 特价分组-稳定（Seedance） |
| --- | --- | --- |
| 尺寸 | **必须** `size` = 比例×清晰度推导；CF 模型用大写 `2K`/`4K` | 只用 `aspect_ratio`，**无 size** |
| 参考视频/音频字段 | `reference_videos` / `reference_audios` | `videos` / `audios` |
| 首尾帧 | `workflow_id: "fl2v"`，1–2 张图 | 不支持 |
| 清晰度 | 每个模型固定（模型 ID 里就带了 768p/1080p/2K/4K） | 同上（480p/720p/1080p） |

### 改造要点

- **后端派生上游没发布的能力**（`model/video_model_capability.go`）：H3 的比例→尺寸表（取文档 §5.1）、H3 系支持首尾帧。在 `ModelCatalog()` 读取时补齐，所以**不需要重新 sync 账号**；上游若哪天自己下发了，以上游为准。
- **画布配置多下发 4 个字段**（`resolution` / `ratio_sizes` / `requires_image` / `audio_requires_image`），前端据此决定「控件是否存在 + 取值有哪些」。
- **面板只渲染模型支持的东西**：清晰度改为只读展示（模型固定），像素尺寸格子换成比例选择 + 「实际提交尺寸」，秒数来自模型的 `durations_seconds`，参考图 / 参考视频 / 参考音频按各自上限决定显示与隐藏，生成模式（全能参考 / 首尾帧）只在模型支持时可切换。普通渠道模型（无能力数据）**保持原样**不受影响。
- **参考视频 / 参考音频第一次真正接上**（`POST /api/sd-media/upload` 的 `type=videos|audios`），首尾帧提交 `workflow_id=fl2v` 且最多 2 张图。
- **前端只发一套规范字段**，`relay/channel/task/ctmoai/adaptor.go` 按账号翻成对应方言。

### 顺带修掉的真 bug

1. **整个 SD 账号原本调不通**：SD 账号的 `supported_endpoint_types` 是 `["openai"]`，H3 是 `["openai-video"]`，而中继只认后者，SD 的 8 个模型会被直接拒。
2. **`max_*` 三态被压成两态**：后端把上游缺失值归一成 `-1`（不设限），`0` 才是不支持；旧前端用 `max > 0 ? max : 10` 把「不设限」和「不支持」混在一起。
3. **前端硬编码的模型名在线上不存在**：`seedance2.0-stable-full-480p` / `fast-720p` / `facecheck-720p` 等分支永远不会命中真实目录（真实是 `sd-2-vip-480`、`seedance2.5-stable-480p`）。
4. **`buildVideoConfig` 会把比例改写成像素**（`normalizeVideoSize("16:9") → "720x1280"`），对按比例寻址的 catalog 模型是错的。
5. **重复实现**：`controller/` 与 `service/` 各写了一份一模一样的 relay 元数据构建函数，已合并为 `service.VideoAccountRelayMeta`。

---

## 三、验证

| 范围 | 结果 |
| --- | --- |
| `go build ./...` / `go vet` | 通过 |
| `go test ./...` | 36 个包全绿 |
| `relaykit` 独立构建（`GOWORK=off`） | 通过 |
| 子应用 `tsc --noEmit` | 清洁 |
| 子应用 vitest（`npm run test:canvas`） | 23 项通过（含新增 7 项能力测试、4 项请求构造测试） |
| 父应用 `tsgo -b` | 清洁 |
| 父应用 vitest | 234 项通过 |
| `vite build` + 产物校验 | 新文案/`reference_videos`/`workflow_id`/`fl2v`/`ratio_sizes`/`v0.19.0` 均已入包 |

新增单测锁定：H3 比例→尺寸表（768p/1080p/CF）、首尾帧派生、Seedance 不受影响、`max_*` 三态、比例与秒数吸附、请求体按能力生成（size / fl2v / 参考视频音频 / 未支持的素材类型不上传）。适配器新增 6 项：两种 endpoint 标签、非视频 endpoint 拒绝、`requires_image` 生效、fl2v 允许与拒绝、H3 方言。

---

## 四、尚未验证 / 待办

- **未发布**，因此线上未验证。发布后建议按上次的零成本手法验证：素材上传在解析账号前不触上游，可用 1×1 PNG 打 `POST /api/sd-media/upload` 走通「密钥分组 → 账号 → 上游凭据」；另外这次要额外确认 **SD 账号的模型现在能通过 endpoint 校验**（之前必被拒）。
- 画布配置接口 `/api/canvas/config` 是会话鉴权，无法用 `sk-` 密钥探测；浏览器端联调需要管理员会话。
- 首尾帧（`fl2v`）只做了准入与请求构造验证，**没有真实发起过生成任务**（会有费用）。
