# 项目长期约定

## 环境
- `go` 不在默认 PATH，需 `export PATH="/opt/homebrew/bin:$PATH"`（go1.26.1）。
- `bun` 未安装；前端脚本可用托管 node 直接跑：`export PATH="/Users/guochangrong/.workbuddy/binaries/node/versions/22.22.2-3/bin:$PATH"`。

## i18n（web/src/i18n/locales）
- 语言包结构是 `{ "translation": { "<英文原文>": "<译文>" } }`，**不要用 JSON.parse/stringify 回写**：`en.json` 里有一个故意混淆的键 `footer.new\u0061pi.projectAttributionSuffix`，JSON 往返会把 `\u0061` 解码成 `a` 从而改坏内容。
- 正确流程：把英文键加到 `en.json` → 运行 `node scripts/sync-i18n.mjs`（会按 en 顺序重写所有 locale 并补齐缺失键、更新 `_reports/_sync-report.json`）→ 再手工把目标语言的值改成译文 → 再跑一次 sync 让报告数据同步。

## 视频创作 / 专属视频账号（video_accounts）
- **上游现为 Gavin2API 契约（2026-11-10 起）**：只收 15 个顶层字段——`model/prompt/duration/seconds/aspect_ratio/resolution/quality/generation_mode/audio/watermark/prompt_enhance(string!)/image_url/start_frame_url/end_frame_url/guidances`；**旧的 `images`/`input_reference`/`reference_videos`/`reference_audios`/`size`/`workflow_id`/`mode` 一律 400**。适配器负责翻译（单图→`image_url`、首尾帧→`start_frame_url`+`end_frame_url`、多图/混合→`guidances.image_reference|video_reference_base|audio_reference`）。
- **上传必须走 `/v1/videos/uploads`**（旧 `/api/sd-media/upload` 404），且**上游返回的素材 URL 带鉴权、其生成服务取不到**（→ 503 VIDEO_UPSTREAM_UNAVAILABLE）。所以我方上传接口现在返回**自建公网地址** `/v1/videos/media/<账号ID.media_id.HMAC(账号密钥)>`（免鉴权、不可枚举），由 `ServeVideoAccountMedia` 回源转发（支持 Range）。
- **对外契约（v0.3.36 起，面向下游/agent）**：`GET /api/video-creation/catalog`（返回 balance_quota + 模型能力 + CNY 单价）、`POST /api/sd-media/upload`（multipart `type`+`file`，返回我方公网 `url`/`images[]`）、`POST /v1/videos`、`GET /v1/videos/{id}`、`GET /v1/videos/{id}/content`（需鉴权）。**入站字段是旧的 CTMOAI 风格**（`images`/`input_reference`/`workflow_id:"fl2v"`/`reference_videos`…），由适配器翻译成上游新契约；`size` 被忽略；`prompt` 必填（本地 400）。客户端 `Idempotency-Key` 会透传但**上游不去重**（同 key 重发会建两个任务）。文档 `outputs/moligate-video-api-2026-11-10.md`。
- 状态：提交 202 + `job_id`；轮询 `GET /v1/videos/{id}`；下载 `/v1/videos/{id}/content`；提交必须带 `Idempotency-Key`。
- **计费币种已确认（2026-11-10）**：上游按**人民币**计费；平台 `USDExchangeRate=1`（1 美元额度=1 人民币额度）。三个模型已设 **CNY 显式定价**（`billing_pricing`）：768p 0.115、1080p/cf-2k 0.1725 元/秒；4 秒 768P 实扣 quota 230000 = **¥0.46**（分组倍率 1）。改价在后台「视频线路 → 定价」或分组倍率。

- **上游地址是账号级字段 `base_url`**（v0.3.25 起；空值回落 `VideoAccountBaseURL = video.ctmoai.com`）。管理接口只接受「域名 + http(s)」，路径由网关拼接；后台弹窗可编辑。中继走 `ContextKeyChannelBaseUrl`，目录同步走 `FetchVideoAccountModels(ctx, baseURL, apiKey, proxy)`。
- **目录有两代字段名**（v0.3.26 起都认）：旧 `durations_seconds/ratios/max_images/pricing`；新 `durations/aspect_ratios/max_references/supports_start_frame|end_frame/pricing_variants`。**上游用新名字时旧解析会把价格读成 0（免费出片）** —— 接入新上游后务必核对 `pricing.amount`。
- **提交必须带 `Idempotency-Key`**（新版上游缺了直接 400）：适配器用中继 `info.RequestId`。
- 授权分组：`all`/`*` = 所有密钥分组；**留空 = 谁都不可用**。
- 计费默认按上游价直通（× 分组倍率），要加价用后台「定价」覆盖（`billing_pricing`）。
- 核心约定：**视频账号按「API 密钥所选分组」授权**。用户先建 sk- 密钥、选视频分组，再用该密钥调用；上游 CTMOAI 密钥只留在服务端。不要退化成「按用户可选分组集合」匹配——那等于密钥不参与。
- `service.VideoAccountRequestGroups(c)` 是唯一的请求期授权分组解析入口（密钥分组；`auto` 会展开成具体分组；回落用户分组；都没有则返回 nil 表示不放行）。catalog（`BuildVideoCreationCatalog` / `GetVideoAccountModelsForGroup`）、relay（`middleware.VideoAccountDistribute`）、上传（`controller/video_account_media.go`）必须都走它，否则会出现「创作台看得到、调用被拒」。
- `controller/canvas.go` 的 `canvasCreationModelsForTokenGroups` 把 abilities 渠道模型与视频账号模型合并到同一个密钥分组下，两者都过 `canvasTokenAllowsModel`（密钥自身 `ModelLimits`）；视频模型通过 `canvasModelResponse.Video` 带上 `video_account_token_id`。
- 子应用 `web/infinite-canvas`：`videoAccountTokenId` 挂在 **ChannelModel（模型级）** 而非 ModelChannel（渠道级）；`VideoGenerationTask` 也带 `videoAccountTokenId`，轮询用它而不是重新解析配置。
- `web/canvas-public` 被 .gitignore 忽略，前端改动后需本地 `cd web/infinite-canvas && node_modules/.bin/vite build`（`bun run canvas:build` 需要 bun，本机没装）。子应用单测用 `cd web && npm run test:canvas`。
- 线上真实路由（易记错）：用户侧目录 `GET /api/video-creation/catalog`（`TokenOrUserAuth`，返回 CTMOAI 原始目录，**不含** `video_account_token_id`）；画布配置 `GET /api/canvas/config`（**会话鉴权**，`video_account_token_id` 只在 `group.models[].video` 里下发）；中继 `POST /v1/videos`（`VideoAccountDistribute`）；素材上传 `POST /api/sd-media/upload`；管理 `/api/video-accounts*`。
- 零成本端到端验证：素材上传在 `resolveVideoUploadAccount` 之前不触上游，用 1×1 PNG 打 `POST /api/sd-media/upload` 可验证「密钥分组 → 账号 → 上游凭据」整条链而不产生生成费用。正确密钥应 200 返回 `video.ctmoai.com` 的 URL，错误分组应 503。
- **视频控件只认能力元数据**：前端 `lib/video-model-capabilities.ts` 是「元数据 → 控件与取值」的唯一入口，`VideoSettingsPanel` 无 `capabilities`（或 `known=false`）时保留通用控件（普通渠道）。后端 `model/video_model_capability.go` 派生上游不发布的能力（H3 的比例→尺寸表、首尾帧支持），**派生只在 `ModelCatalog()` 读取时发生，`normalizeAccountModels` 存库时不派生**，改规则**无需重 sync 账号**。
- **`max_images/videos/audios` 是三态**：后端把上游缺失值归一成 `-1`（不设限），`0` 才是不支持。前端：0 → 隐藏控件，正数 → 精确上限，`-1` → 历史回退（图 9 / 视频 3 / 音频 3；非 catalog 渠道图片 7）。
- 素材上传的响应由网关统一成 `payload[mediaType] = [url]`（`images`/`videos`/`audios`），前端按 kind 读数组即可。
- 两套上游方言由 `relay/channel/task/ctmoai/adaptor.go` 归一：前端只发 `images`/`reference_videos`/`reference_audios` 规范字段，适配器按 H3 系（`minimax-h3-` 前缀或 group 含 h3）翻成 `reference_videos`/`reference_audios`，其余翻成 `videos`/`audios`。**注意 `supported_endpoint_types` 两个账号不一致（`openai-video` vs `openai`），判定要两者都收**。
- **首尾帧两个接入都支持**（v0.3.17 起对全部 catalog 模型默认开启；`SupportsFirstLastFrameOverride *bool` 可按模型覆盖，nil = 跟默认）。H3 用 `workflow_id:"fl2v"`（文档）或 `mode:"first_last_frame"`（控制台），两者都会触发上游帧校验；**Seedance 上游控制台同样提供这个模式**（用户确认）。⚠️ 曾经的错误结论「只有 H3 支持」来自错误推理：`supports_first_last_frame` **在 `/v1/models` 里根本不存在**（H3 也没有，而 H3 明确支持），它只在需要会话的 `/api/video-creation/catalog` 里下发 → **网关拿账号密钥读不到**。另：**Seedance 网关不校验 1–2 张帧数**（3 张图 + fl2v 会被接受并建任务），所以「没报错」不能当作「不支持」的证据。
- **上游控制台（chunk `5621`）是比文档更权威的契约来源**，它的请求体是 `{model, prompt, seconds, aspect_ratio?, size?, prompt_enhance:true}`，单图用 `input_reference`、多图用 `images`，单/多个视频音频分别用 `reference_video(s)`/`reference_audio(s)`；`size` 只对 `group === "minimax-h3"` 给默认值。取上游资料的路径：文档正文 `/docs-content/<name>.md`；控制台代码 = 主包 `index.<hash>.js` 里搜路由拿到 `n.e(<chunkId>)`，再用主包的 chunkId→hash 映射表拼 `static/js/async/<id>.<hash>.js`。
- **零成本探测上游**：只有**请求期校验**才保证不建任务——「无效秒数」「超过 `max_images` 的图片数」。**不要**用「不可抓取的 URL」当安全垫：上游**不在请求期**抓参考素材，会真的建任务（曾因此误建 3 个，后都 failed 未计费）。素材上传则在解析账号前不触上游（1×1 PNG 打 `POST /api/sd-media/upload`，正确分组 200 / 错误分组 503）。
- **跨方言的字段拼写必须由能力数据决定，不许推断**：`VideoModel.Family()`（`minimax-h3` / `seedance`，未知回退 seedance）经画布元数据 `family` 下发，前端据此决定单图用 `input_reference`（仅 H3，SD 文档的字段表里没有这个字段）还是 `images` 数组。适配器侧用 `contextKeyInputReferenceOnly` 保留调用方选的形式，不再一律改写成 `images`（首尾帧例外，固定用数组）。
- 我们对 catalog 模型发出的请求体（对齐上游控制台）：`{model, prompt, seconds, prompt_enhance: true, aspect_ratio?, size?, images|input_reference?, reference_videos?, reference_audios?, workflow_id?/mode?}`。`prompt_enhance` 是未公开字段但控制台总是发，不发就走未增强管线；它是 `TaskSubmitReq.PromptEnhance *bool`（指针以区分「没发」与「显式 false」），JSON 与 multipart 都支持，`metadata` 不能覆盖它。
- **素材上传上限 10/50/30MB**（图片/视频/音频），三处一致：网关 `controller/video_account_media.go`、上游控制台的前端表、画布的 `referenceUploadLimits`。**音频没有时长限制**（文档与控制台都没有），别把历史上那句「2–15 秒」加回来。
- 视频模型的价格：`canvasVideoModelMetadata` 下发 `pricing_mode` + `pricing_amount` + `pricing_currency`（取 `EffectivePricing()`，含管理员覆盖），按秒模型面板显示单价与本次预估，按次模型显示单价。计费本身走 `helper.VideoAccountPriceHelper`（CNY→USD + 分组倍率）。

## 子应用 web/infinite-canvas 是 vendored fork（升级必读）
- 来源 `basketikun/infinite-canvas`，版本与上游 commit 记在 `NOTICE.md`，**升级用三方合并**（base = 旧的 vendored 版本、ours = 本地 fork、theirs = 新版本）：逐文件比较，ours==base 取 theirs、base==theirs 留 ours、两边都改跑 `git merge-file -p --diff3`。本地刻意删过上游文件（`media-size.ts`、`local-proxy.ts`、`canvas-selection-toolbar.tsx`、`config-local-proxy.tsx`、`use-agent-bridge.ts`），要尊重删除。
- 版本号有 4 处：`VERSION`、`package.json`、`src/constant/env.ts`+`src/lib/canvas/plugin-runtime.ts` 的回退值、`vite.config.ts` 的 `DEFAULT_CANVAS_VERSION`（另 `package-lock.json` 根版本）。
- 子应用测试用父应用 vitest：`cd web && npm run test:canvas`（配置 `web/vitest.canvas.config.mts`）。上游的 `bun:test` 测试不适配，已移植为 vitest。
- 子应用 `prettier --check .` 长期不通过（本地风格与上游 .prettierrc 不同），是既有状态，**不要**批量 `--write`。

## 首页（public homepage）配色
- 首页配色全部在 `web/src/styles/index.css` 的 **654–2314 行**，且该区间内**只有 `.home-*` 选择器**。⚠️ 里面**有两段 `.home-page`**：前一段是废弃的青绿系，后一段（注释 `Reference-aligned light homepage`）因同选择器后定义而生效——改配色认准后一段。首页无暗色变体。
- **首页必须与后台（控制台）同色系**：白/`#fafafa` 底、`#e5e5e5` 描边、`#0a0a0a` 主文字、`#606060` 次要文字、主色蓝 `#379ae9`（hover `#2a86dd`，浅色 `#d6eafc`/`#e8f3fd`）。后台调色板定义在 `web/src/styles/theme.css` 的 `:root`（light，oklch）。
- **模型族标签点色是语义色，永远别跟着主题改**：`#f97316`（橙）/`#16a34a`（绿）/`#d97706`（琥珀）/`#2563eb`（蓝）/`#64748b`（灰）/`#6b9fb8`/`#8d708f`。
- 重着色脚本 `.workbuddy/recolor-home.py`（无参数=dry-run 打印新旧对照表，`--apply` 才写）；本机验证：`web/node_modules/.bin/rsbuild dev`（端口 3000/3001 常被占，实际多为 3002）+ 无头 Chrome `--no-sandbox` 走 CDP 截图。

## 后台新增列表页的固定套路（订单管理页为范例）
- **后端**：`model/` 里写 `ListXxxForAdmin(query, pageInfo *common.PageInfo)`（用 `common.PageInfo`，返回 `(rows, total, err)`）→ `controller/` 薄封装（`common.GetPageQuery` + `SetTotal`/`SetItems` + `common.ApiSuccess`）→ 路由挂到对应 `xxxAdminRoute`（`AdminAuth`）。**用 GORM 方法/参数化 `Where`，别写裸 SQL**（三种数据库都要能跑）；分页返回 `{page,page_size,total,items}`。
- **前端**：`web/src/features/<x>/{api,types,constants,index.tsx,components/*}`，路由 `routes/_authenticated/<x>/index.tsx` 里 `beforeLoad` 判 `auth.user.role < ROLE.ADMIN` → 跳 `/403`，侧边栏条目加在 `hooks/use-sidebar-data.ts` 的管理员组（**没进 `URL_TO_CONFIG_MAP` 的 url 默认可见**，新功能不用改侧边栏配置）。
- **表格**：`DataTablePage` + `useDataTable({ data, columns, manualPagination: true, pagination, onPaginationChange, totalCount })`；**筛选走 `toolbarProps.customSearch`（自定义输入组）+ `onSearch`/`onReset`/`hasAdditionalFilters`**，这样是「点搜索才查」的表单式；`toolbarProps.filters` 是分面筛选、`additionalSearch`/`expandable` 是额外输入位。⚠️ 未传 `columnFilters` 时老代码会崩（已修成 `?.length ?? 0`）。
- **订单/时间范围**：`@/components/compact-date-time-range-picker`（从 usage-logs 提上来的）；`Date` → unix 秒在前端换算，接口只收秒。订单台账在 `model/order.go`（`GET /api/order/admin/list`），**合并两种来源**：静态 UNION ALL 把 `subscription_orders` + `top_ups` 投影成同列集（`kind`），筛选/排序/分页都在派生表上用 GORM builder（UNION 内不带用户输入保证可移植）；套餐名从 `plan_snapshot` 解析。
- **i18n**：新键**文本插入** `en.json`（按 `localeCompare` 定位置，**绝不能 JSON.parse+stringify 回写**）→ `node scripts/sync-i18n.mjs` → 填 zh/zh-TW/vi/fr/ja/ru → 再跑一次 sync。**提交时显式列路径，别 `git add -A`**（会卷进用户要求保持未跟踪的 `web/vitest.canvas.config.mts`）。
- **验证**：新建的页面必须做**真实渲染验证**（见 skill `moligate-admin-list-page`）：临时二进制 + 全新 SQLite + `/api/setup` 建管理员 + 注入 `new_api_refresh` cookie 到无头 Chrome。

## 部署（生产 64.83.15.114，4h8g，域名 moligate.com）
- 线上版本：**v0.3.24**（2026-10-13 15:11 上线：修复后台套餐编辑的价格输入上限——误带 `max={100}` 导致 >¥100 的价格被浏览器拦下，改为 9999 与后端一致；另含 10-13 的国模套餐调价数据变更[售价=总额度×0.28：84/179.2/420/770/1680]）。v0.3.23（套餐加模型自动同步有效订阅）、v0.3.22（套餐说明展示扣费倍率）、v0.3.21（钱包兑换入口）、v0.3.20（订单台账并入兑换码）、v0.3.19（排除套餐镜像行）、v0.3.18（订单管理页）。报告 `outputs/cn-plan-pricing-2026-10-13.md`。⚠️ `/tmp` 的部署脚本与临时二进制会被系统清掉，丢失后需重建。
- ⚠️ **用户会自己提交并打标签发布**（v0.3.17 就是用户自己在 09-17 23:54 打的，作者 `Gavin <guochangrong2833@163.com>`）。用户说「发版」时，**先 `git log --oneline origin/main..main` + `git tag --list | tail` 确认是不是已经发过**，别重复发一个空版本。
- **版本号取自 tag**：`ghcr-image.yml` 构建前 `echo "$GITHUB_REF_NAME" > VERSION`，Dockerfile 用它注入 Go `common.Version` 与前端 `VITE_REACT_APP_VERSION` → 发版**只需打 tag，不用改 `VERSION`/`package.json`**（仓库里 `VERSION` 长期是 v0.3.1，陈旧但无害，别去"修"）。
- 流程：本地提交 → 打 `v*` 标签并推 `main`+tag → GitHub Actions `ghcr-image.yml` 出 `ghcr.io/asf26/moligate:<tag>` → 服务器 `/root/new-api` 跑 `docker compose`。
- **查构建状态**（本机无 `gh`）：仓库公开，`curl "https://api.github.com/repos/asf26/moligate/actions/runs?per_page=10"` 按 `head_branch == <tag>` 找，看 `status`/`conclusion`。脚本 `/tmp/poll-image-build.sh <tag>`。
- 用 `/root/deploy-moligate.sh <tag> <expect_revision>`（本地副本 `/tmp/deploy-moligate.sh`）：只改 compose 里 new-api 的镜像 tag 并 `up -d --no-deps new-api`，切换前快照 `docker-compose.yml.rollback-<OLD_TAG>-<STAMP>`，**不碰 postgres/redis/subpilot**。回滚 = 把快照 mv 回 `docker-compose.yml` 再 `up -d --no-deps new-api`。快照只保留最新两个，旧的删前已归档到 `/root/new-api-compose-snapshots-20260917T081859.tar.gz`。
- Dockerfile 内 `bun run build` = `canvas:build` + `rsbuild build`，canvas 前端随镜像构建，无需手工上传 `web/canvas-public`。**画布不以文件形式落地**：`web/dist` 被内嵌进 Go 二进制，验证是否发新版要 `grep -a <关键字> /new-api`（容器内），按文件 `find` 找不到。镜像内 JS hash 与本地不同属正常。
- 本机无 `sshpass`/`rsync`/`gh`/`timeout`：用 `/tmp/rssh.exp`（expect）走密码 SSH，脚本 base64 管道投递。生产 postgres 用户是 `root`（不是 postgres），库 `new-api`。
- **踩坑（必记）**：`echo <b64> | base64 -d | bash` 形式投递时，脚本里的 `docker compose exec -T` 会读走 stdin，把管道中**剩余的脚本吞掉**（表现为只能看到第一条命令的输出）。改为 `echo <b64> | base64 -d > /tmp/x.sh && bash /tmp/x.sh`。

## 订阅套餐（subscription_plans）
- **模型访问是购买时快照**（`user_subscriptions.included_models`；非空即白名单，不回退模型族；运行时**无缓存**、每请求直读库）。**v0.3.23 起**：管理员改套餐时自动把「新增模型」追加进该套餐所有有效订阅（只加不减；无快照的模型族订阅不动）。历史补丁脚本：`/tmp/fix_subs.py`（幂等，读套餐清单 vs 订阅快照求差后 UPDATE）。
- ⚠️ 写 `included_models` 这类 `serializer:json` 列时，`Update(col, []string)` **不会自动序列化**（SQLite 报 `row value misused`）——必须 `common.Marshal` 成字符串再写。
- **在售清单现状（2026-10-01 刷新）**：CC Max 10 个（含 claude-fable-5/-1、claude-opus-5-5）、Kiro 7、GPT 11（含 gpt-6 系 / gpt-5.6 / gpt-5.3-codex-spark）、Gemini 5（3.1-pro-preview + 3.5~3.8-flash）、国产 16（含 qwen3.7/3.8 系）、GPT Image 3、香蕉 2 —— **全部有实际渠道，幽灵 0**。
- **判定「新上模型」看三处**：渠道 models 列表、`billing_setting.billing_mode`/`billing_expr`、`ModelRatio`/`ModelPrice`；三者一致才写进套餐。**内部变体不进清单**：日期后缀、`-thinking`、`-openai-compact`、`Codex Auto Review`。
- 未接线但已配价（等渠道）：`claude-sonnet-5-5`、`qwen3.7-plus`；未加（实验性）：`deepseek-v4-flash-vision-exp`。
- **一致性铁律**：`included_models` 只能写「在该套餐 `applicable_groups` 内有可用 ability 的模型」。前端卡片直接按清单长度显示「包含 N 个模型」，写多了就是虚假承诺；清单里的模型若不在套餐分组，用户调用时**不命中套餐**（走钱包或报额度不足）。
- 字段语义：`total_amount`/`daily`/`weekly`/`monthly` = **0 表示不限**（危险值，别为了美观改 0）；生图套餐靠 `bonus_resources[].resource_type="image_count"` 授权，按张预扣、按上游实际返回张数结算（gemini 由 `recordGeminiImageCount` 数 inline 图片，openai images 走 `n` 比例）。生图授权 key 归一：`gpt-image-2*` → `gpt-image-2`，其余生图模型 → `nano-banana`（见 `service.subscriptionResourceRequest`）。
- 生图套餐的 `total/daily/weekly/monthly` 是占位值 `1`（=$0.000002）：生图请求走次数授权不受影响。**任何读这些字段的 UI 都要特判生图套餐**——`web/src/features/wallet/subscription-usage-page.tsx` 已有 `QUOTA_PLACEHOLDER_LIMIT = 1` + `isImagePackage()`（有 image_count 授权且 `amount_total <= 1`），套餐行改显示「已用张数 次」、顶部 KPI 改显示「剩余生图次数」；含真实额度的套餐照旧画额度条。别把占位值改成 0——额度 0 在订阅语义里是「不限」，会把非生图调用放进无限额度。
- **开卖三件套**：`sale_enabled=true` + 清空 `badge_text`（残留「暂不售卖」会出现「能买却挂暂不售卖」）+ 确认 `included_models`/`applicable_groups`。服务端守卫 `plan.IsPurchasable()`（= enabled && sale_enabled）在 4 个支付 controller 里都拦。
- **`allow_wallet_overflow`（额度用尽后允许使用钱包余额）是购买快照，不是实时读套餐**：购买时从套餐复制进 `user_subscriptions.allow_wallet_overflow`，运行时 `UserActiveSubscriptionsAllowWalletOverflowForModel` 只看快照（任一条可服务该模型的活跃订阅为 false 就阻止回落）→ **改套餐只影响新购买**。管理端抽屉文案 = `Allow wallet balance after quota used up`。2026-09-21 已把 35 个在售套餐全开（Grok 草稿除外，它们无法保存，见下）。
- **未知 model_family 的套餐无法通过管理端保存**：`EffectiveBillingRatio()` 只认 ccmax/kiro-claude/gpt/gemini/chinese/gpt-image/banana，未知 family 回落 0，管理端保存要求 `billing_ratio > 0`，报错「该模型系列没有默认扣费倍率，请填写大于0的套餐固定扣费倍率」。Grok（35-39）草稿即因此保存不了。
- **改套餐必须走管理端 API**（只有它会 `InvalidateSubscriptionPlanCache`）：`GET /api/subscription/admin/plans` 取全量 → 改字段 → `PUT /api/subscription/admin/plans/:id`，载荷是 `{"plan": <整份 plan>}`（全字段覆盖写，必须回填后再改）；`PATCH .../plans/:id` 只能切 `enabled`。
- 管理端鉴权：PAT = `users.access_token`（role>=100 的行，如 root `guochangrong`），`Authorization: Bearer <pat>` 直连 `http://127.0.0.1:3000` 即可（无需额外头）。
- 支付配置（options 表）：`PayAddress=https://zpayz.cn`、`EpayId`/`EpayKey`、`PayMethods=[微信/wxpay]`、`payment_setting.compliance_confirmed=true`；用户级资格看 `users.top_up_enabled`；`Price=1`（¥1=$1）、`QuotaPerUnit=500000`（150,000,000 额度 = $300）。
- **下单零成本验证**：`POST /api/subscription/epay/pay {plan_id, payment_method:"wxpay"}` → 200 返回 `url: https://zpayz.cn/submit.php` + 签名参数（真实拉起收银台，但可付款前中止）；负例用未开卖套餐应得「套餐暂未开放售卖」。测完把测试订单带守卫置过期：`UPDATE subscription_orders SET status='expired', complete_time=... WHERE trade_no='...' AND status='pending'`。
- 现状（2026-09-17）：35 个套餐已开卖（id 10-34、40-49），Grok 35-39 仍为不开卖草稿；生图两族 = 40-44 GPT Image（分组 `gpt-image-2`，倍率 0.1 = ¥0.10/张）、45-49 香蕉生图（分组 `Nano Banana`，倍率 0.15 = ¥0.15/张，旗舰档 ¥0.12/张）。- **订阅套餐选路**：`NewBillingSession`（`subscription_first` 默认）先问 `HasActiveUserSubscriptionForModel`（按 `applicable_groups` + `included_models`/`model_family` 匹配），再在**同一事务里遍历所有 active 订阅**、跳过超限的（`subscriptionUsageHasCapacity`）——多套餐回退是**正常工作**的。**踩坑**：套餐 `included_models` 不含某模型时，该模型的请求会**静默走钱包**（`billing_source=wallet`），用户看着像"第二个套餐没生效"。2026-11-19 全站 40 个套餐都没包含 `gpt-6.2-*`，已通过管理接口给 plan 20–24（GPT 五档）补上（11→13 个模型，价格额度未动），并在期订阅自动扩展。另：套餐计价 group_ratio 固定为 plan ratio（1.0），钱包用分组倍率（pro号池=0.2），因此套餐额度消耗是钱包的 5 倍。
- **s10（s10.neogate.io / 38.58.58.123，v0.2.33）**：`/root/new-api` 的 `new-api` 容器（别碰同机 newapi2 v0.2.11 与 neogate 三件套）；**没有管理员 access_token**，改配置只能「SQL 写回 + docker restart new-api」（约 6s 恢复）。2026-11-19 已修 `gpt-6.2-*` 的 `cc12h` 表达式（备份 `/tmp/s10_billing_expr.bak.json`）。其 GPT 渠道 id=17 → `moligate.gavinteam.store` = 生产机上 **sub2api**（127.0.0.1:18090）账号池；该池账号 403，`no available OpenAI accounts supporting model: gpt-6.2-astra`，故 s10 的 gpt-6.x 仍 502（待补/换 OpenAI 账号）。
- **分级计费表达式（billing_setting.billing_expr）**：变量只有 `p/c/cr/cc/cc1h/len/img/img_o/ai/ao/tier/param/header/has/hour/minute/weekday/month/day/max/min/abs/ceil/floor`；**未定义变量不会编译失败，而是运行时报 `<nil> * int`**。排查手法：导出整份 expr 到 `/tmp/exprs.json`，用临时测试调 `billing_setting.SmokeTestExpr` 逐条跑（务必 `-count=1`）。**v0.3.37 起保存时会逐条 smoke test**，跑不通直接 400 并点名模型（`controller/option.go#validateBillingExprOption`）。报告 `outputs/gpt-6.2-pricing-fix-2026-11-19.md`。
- **脚本注册自动封禁（2026-11-03）**：服务器 `/root/bot-guard.py` + `/etc/cron.d/bot-guard`（每 10 分钟）——规则 A=IP 在黑名单、B=英文人名+同 IP 近 24h ≥2 账号、C=英文人名+10 分钟全站 ≥3 注册；封禁走管理接口，并自动扩充 `/etc/nginx/blocklists/moligate-bot-ips.conf`（≥2 封禁账号且 0 正常用户）+ reload；日志 `/root/bot-guard.log`、状态 `/root/bot-guard.state`。**「英文人名」不能单独当依据**（老用户 7 个命中含 3 个重度）。⚠️ **3000 端口曾以 0.0.0.0 暴露公网，机器人绕过 nginx 直连**，已改 `127.0.0.1:3000:3000`；改端口在 `docker-compose.yml`，改后 `docker compose up -d --no-deps new-api` 会重建容器（约 30s）。报告 `outputs/bot-guard-automation-2026-11-03.md`。
- **脚本注册 IP 封禁（2026-11-03）**：444 个脚本账号里 426 个来自 90 个 IP（`8.219.150.152` 一个 IP 就 219 个），已在**宿主机 nginx** 封 89 个（`/etc/nginx/blocklists/moligate-bot-ips.conf`，include 在 `conf.d/moligate.conf` 的 moligate.com server 块内；排除 Cloudflare 共用段）；实证：临时 deny 127.0.0.2 → curl --interface 返回 403。**注册入口无防护**：`/api/status` 的 `turnstile_check=false`、注册即送 $0.3。报告 `outputs/bot-ip-block-2026-11-03.md`。
- **脚本注册清理（2026-11-03）**：10-01 后注册 465 个，判定脚本注册 444 个已全部封禁（`status=2`，未删除）；识别三要素＝10 分钟批量聚集＋英文人名(+数字)用户名＋零调用/零充值/`top_up_enabled=false`（424 个建过 key）。保留 21 个（含真实付费用户）。封禁走 `POST /api/user/manage`（有限流，需分批+退避）；封禁后 token 行仍 status=1 但鉴权按用户状态拒绝（403 User has been banned）。报告 `outputs/bot-signup-cleanup-2026-11-03.md`。
- 线上版本：**v0.3.29**（2026-10-28 17:50 上线：视频线路列表页——去掉 API 地址列，改为「模型价格」逐行列出，`+N` 悬浮显示全部模型与价格；含 v0.3.28 的定价倍率一键填充、v0.3.27 的账号级地址/新版目录/幂等头）。更早：v0.3.24（套餐价格输入上限）、v0.3.23（套餐加模型自动同步）、v0.3.22（套餐说明展示倍率）、v0.3.21（钱包兑换入口）、v0.3.20（订单台账并入兑换码）。报告 `outputs/video-line-gavinteam-2026-10-28.md`。⚠️ `/tmp` 的部署脚本与临时二进制会被系统清掉，丢失后需重建。
