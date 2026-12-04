# 视频链路：修复清单与最终状态

## 一、当前卡点

**线上仍是 v0.3.15，SD 账号整条链是死的**，修复都在本地未发布。线上零成本实证（用「视频-H3」分组密钥打 `POST /v1/videos`，给无效秒数保证 400、不产生任务）：

| 请求 | 线上返回 |
| --- | --- |
| `sd-2-vip-480` | `invalid_model` — **not available on the OpenAI video endpoint** |
| `minimax-h3-original-768p` | `invalid_seconds` — 正常过了 endpoint 校验 |

SD 报 `["openai"]`、H3 报 `["openai-video"]`，中继只认后者。**发布后即解决。**

---

## 二、首尾帧：SD 支持（原结论已作废）

> **本节已重写。** 我原先写「SD 不支持首尾帧，四条证据一致」——**那是错的**，错在推理方式，不是证据不足。

### 我错在哪

我用「3 张图 + `fl2v` 是否被拒」来判断支持与否，而 **Seedance 网关根本不校验 1–2 张的帧数**：3 张图 + 有效秒数 + `fl2v` 会**直接创建任务**。于是「没有被拒」被我读成了「不支持」。这个逻辑反过来才是对的——**没有校验 ≠ 没有功能**。

我还用「SD 的 `/v1/models` 里没有 `supports_first_last_frame`」当证据。但 **H3（明确支持 fl2v）的 `/v1/models` 里同样没有这个字段**（0/8）。字段缺失在这条路径上不构成任何证据。

### 真正的根因

`supports_first_last_frame` **不在 `/v1/models` 里下发**。它只在 `/api/video-creation/catalog` 出现，而那个接口**需要控制台会话**（用账号密钥打过去 401）。CTMOAI 的控制台能读到它、据此显示首尾帧入口；**我们的网关拿账号密钥读不到**，所以只能靠推断了——而推断错了。

### 已修（提交 `72702f1b7`，本地未发布）

- `WithDerivedCapabilities()` 对**全部 catalog 模型**开启首尾帧（不再限定 H3 系）。
- 新增 `SupportsFirstLastFrameOverride *bool`：管理员可按模型覆盖，`nil` = 跟默认。走账号更新接口的 `model_capabilities` 字段（照现有 `billing_prices` 的模式），`nil` 清除，**跨 sync 保留**。
- 派生只在 `ModelCatalog()` 读取时发生；`normalizeAccountModels` 存库时不派生（存的是上游原样），这一点由测试锁定。
- 前端无需改动：`supports_first_last_frame` 一路流到面板的「生成模式」，SD 模型现在会出现「全能参考 / 首尾帧」。

### 附带确认的两件事

- **文档的请求字段表是对的**，但它列的 9 个模型（`seedance2.0-stable-*`）与线上实际的 8 个（`sd-2-vip-*` / `seedance2.0-select-*` / `seedance2.5-*`）**完全没有交集**——文档已过时，所以「文档没写」不能推翻功能存在。
- 上游只有 3 篇文档：`special-stable`、`minimax-h3`、`sensenova-image`（已从控制台 chunk `3866` 枚举确认）。

### 我造成的副作用

探测时在上游 SD 账号上建了 **3 个任务**（我当时以为「不可抓取的图片 URL」会让请求在抓取阶段失败，但上游**不在请求期**抓参考素材）。三个任务状态均为 `failed`，未产生费用。教训已记：只有「无效秒数」「超图片数上限」这类**请求期校验**才保证零成本。

---

## 三、本轮修掉的问题

### 1. 画布上连接的视频/音频参考节点被静默丢弃（`ca3a7c813`）
`NodeGenerationContext` 有 `referenceVideos`/`referenceAudios`，还写进了节点 metadata，但 `project.tsx` 两处 `requestVideoGeneration(...)` 只传了 `referenceImages` → **连了等于没连，且不报错**。已加映射并在首次生成与重试两处传上。

### 2. 单图参考走错工作流（`b6e248ccb` + `03b0fc354`）
文档明说「只要 `images` 非空，网关就会自动选择多参考图工作流」。单张参考图本应走单图字段（H3 §6.3），我们却一律发数组 → 走的是多参考图工作流。

已改：**H3 系**单图发 `input_reference`；**SD 保持 `images` 数组**（SD 文档的请求字段表是穷举的，其中没有 `input_reference`）。为此新增 `VideoModel.Family()` 并经画布元数据下发，适配器用 `contextKeyInputReferenceOnly` 保留调用方选的形式；首尾帧固定用数组（该模式就是这样提交的）。

### 3. 从不发 `prompt_enhance`（`b6e248ccb`）
控制台**总是**发 `prompt_enhance: true`，我们不发 → 一直走未增强的管线。已作为一等字段补上（JSON + multipart，`metadata` 不能覆盖）。

### 4. 首尾帧只发了一种字段名（`b6e248ccb`）
H3 文档用 `workflow_id:"fl2v"`，控制台用 `mode:"first_last_frame"`。现在两个都发。

### 5. 界面看不到价格（`b6e248ccb`）
只下发了 `pricing_mode`、没有金额，用户点生成前不知道花多少。现在下发 `pricing_amount`/`pricing_currency`（取 `EffectivePricing()`，含管理员覆盖），面板新增「费用」组：

- 按秒：`¥0.23/秒 · 本次约 ¥2.30`
- 按次：`¥4.50/次`

### 6. 素材体积不校验 / 缺图不提示（`b6e248ccb`）
- 上传按网关同一套上限做前端校验：**10 / 50 / 30 MB**（与控制台的表 `J={images:10,videos:50,audios:30}` 完全一致），按文件名提示。
- 参考视频/音频缺参考图时提前拦下。上游契约要求混合素材时至少 1 张图。

### 7. `max_video_duration_seconds` 未采集（`b6e248ccb`）
`upstreamVideoModel` 漏了这个字段，现已采集（约束实际仍由 `durations_seconds` 负责）。

---

## 四、核实后确认「不是 bug」的三项

| 曾列为问题 | 核实结论 |
| --- | --- |
| 参考视频/音频是否必须配图 | H3 文档明写「混合参考素材时仍必须至少提供 1 张 `images` 图片」→ 适配器现有规则正确。运行时无法区分（4 组探测都返回上游的「最多各 3 个 URL」，与有无配图无关） |
| `audio_requires_image` 只下发不校验 | 该规则已被上面那条更宽的「混合素材必须配图」覆盖；当前所有模型都是 `false`，无实际影响 |
| 普通渠道里对不上的硬编码模型名 | 那些名字来自 SD 文档的模型表，且这些分支**只有用户自建普通渠道才会走到**（catalog 模型一定带 `videoAccountTokenId`）。属于「没有能力数据时的最佳猜测」，保留 |

**明确不修**：子应用 `prettier --check` 有 62 个文件不通过——既有状态、与本次无关，批量格式化会产出巨大无关 diff，CI 也不跑前端格式。

---

## 五、验证

| 范围 | 结果 |
| --- | --- |
| `go build ./...` / `go vet ./...` | 通过 |
| `go test ./...` | 36 个包全绿 |
| `relaykit` 独立构建 | 通过 |
| 子应用 `tsc --noEmit` | 清洁 |
| 子应用 vitest | **32 项**通过（新增：单图字段按 family 分流、fl2v 双字段、prompt_enhance 透传与显式 false、价格格式化、family 派生、素材映射） |
| 父应用 `tsgo -b` | 清洁 |
| 父应用 vitest | 234 项通过 |
| `vite build` + 产物校验 | `prompt_enhance` / `input_reference` / 费用文案 / `workflow_id` 均已入包 |

---

## 六、提交与状态

```
03b0fc354  fix(video): keep the single-image field to the H3 integration                ← 本地
b6e248ccb  fix(video): match the upstream console's request shape and surface the price  ← 本地
ca3a7c813  fix(canvas): forward connected video and audio references                     ← 本地
d47104195  feat(video): drive the video workspace from model capabilities                ← 本地
7f90a327d  chore(canvas): upgrade vendored infinite-canvas to v0.19.0                    ← 本地
09d661bc2  fix(video): authorize dedicated accounts by the API key's group               ← origin/main，线上 v0.3.15
```

五个提交都在本地，未推送。生产回滚快照已清理（18 → 4 个文件，全部先归档到 `/root/new-api-compose-snapshots-20260917T081859.tar.gz`），当前仍指向 `v0.3.15`。

**发布后建议优先验证 SD 账号**：那是这次修掉的最严重问题，之前调用必被拒。零成本手法仍是 1×1 PNG 打 `POST /api/sd-media/upload`（不触上游、不产生生成费用），或给无效秒数打 `/v1/videos` 看错误是否已从 `invalid_model` 变成 `invalid_seconds`。

---

## 七、视频账号状态：由运维主动删除（非事故）

**2026-09-17 18:43，两个视频账号由管理员从后台删除**（用户确认是有意操作，不是误删、也不是部署引起的）。生产日志：

```
18:43:52 | 200 | 134.195.101.197 | DELETE /api/video-accounts/1
18:43:54 | 200 | 134.195.101.197 | DELETE /api/video-accounts/2
```

`pg_stat_user_tables` 中 `video_accounts` 的 `ins=2 del=2`，此后为 0 行。删除后 `/v1/videos` 对所有视频模型返回：

```
model_not_found | 分组 视频-H3 下模型 sd-2-vip-480 无可用渠道（distributor）
```

**影响**：在账号重新添加之前，视频创作台与视频中继都不可用——这是账号配置的状态，不是代码问题。

**重新添加所需**：上游 `https://video.ctmoai.com`；H3 账号 key + 分组 `视频-H3`；SD 账号 key + 分组。模型目录添加后 sync 即可从上游 `/v1/models` 取回。（服务器上的 `/root/new-api.dump`（6/13）与 `/root/backups/*.sql`（7/31）都太旧，不适用。）

**为什么不只删掉就算**：账号一旦为空，`canvasVideoModelMetadata` 无从产出，首尾帧修复也无法在浏览器里验证。所以这一段是「待账号恢复」的阻塞项，而不是待办。

---

## 八、首尾帧修复的验证覆盖（截至本次）

| 层级 | 覆盖方式 | 状态 |
| --- | --- | --- |
| 派生规则 | `TestFirstLastFrameIsEnabledForEveryCatalogModel`、`TestAdministratorOverrideWinsOverTheDerivedDefault` | ✅ |
| 覆盖开关的读写与清除 | `TestSetModelCapabilityOverridesSetsAndClears` | ✅ |
| 覆盖值跨 sync 保留 | `TestNormalizeAccountModelsPreservesCapabilityOverridesAcrossSync` | ✅ |
| 存库不派生、读取才派生 | `TestNormalizeAccountModelsLeavesTheCapabilityOverrideUnset` | ✅ |
| **画布元数据下发**（面板「生成模式」的来源） | `TestGetCanvasConfigExposesCapabilitiesAndPriceForASeedanceModel`、`TestGetCanvasConfigHonoursACapabilityOverride` | ✅ |
| 请求构造（SD 模型首尾帧发 fl2v + mode + ≤2 图） | 画布单测 | ✅ |
| 浏览器实际渲染 + 真实生成 | 需要账号存在 | ⏳ 待账号恢复 |

后端 36 包全绿；画布 33 项；父应用 234 项；`tsc`/`tsgo` 清洁。

**待发布**：`72702f1b7`（修复）与 `6e977503c`（测试）仍在本地，未推送、未发布。
