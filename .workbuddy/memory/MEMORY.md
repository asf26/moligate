# 项目长期约定

## 环境
- `go` 不在默认 PATH：`export PATH="/opt/homebrew/bin:$PATH"`。
- `bun` 未装；前端用 `export PATH="/Users/guochangrong/.workbuddy/binaries/node/versions/22.22.2-3/bin:$PATH"`。
- 本机无 `sshpass`/`rsync`/`gh`/`timeout`；SSH 用 `expect`（生产 root@64.83.15.114 已配免密，可直接 `ssh root@64.83.15.114`）。

## i18n（web/src/i18n/locales）
- 结构 `{"translation":{"<英文原文>":"<译文>"}}`；**禁止 JSON.parse/stringify 回写**（`en.json` 有故意混淆键 `footer.new\u0061pi.projectAttributionSuffix`，往返会改坏）。
- 流程：英文键文本插入 `en.json`（按 `localeCompare`）→ `node scripts/sync-i18n.mjs` → 填各语言 → 再跑一次 sync。
- 后端 i18n 只用于「不经过 Web 控制台」的文本（错误返回、邮件）；控制台消息用 `common.NewMessage`/`ApiErrorT`，前端翻译。

## 部署（生产 64.83.15.114，域名 moligate.com）
- 线上版本：**v0.3.37**（2026-11-19 上线，含计费表达式保存时 smoke test）。
- **版本号取自 tag**：`ghcr-image.yml` 构建前 `echo "$GITHUB_REF_NAME" > VERSION`，Dockerfile 注入 Go `common.Version` 与前端版本。**发版只打 tag，不改 VERSION/package.json**。
- 流程：本地提交 → 打 `v*` tag 推 `main`+tag → GH Actions 出 `ghcr.io/asf26/moligate:<tag>` → 服务器 `/root/new-api` 跑 compose。
- 查构建（无 gh）：`curl "https://api.github.com/repos/asf26/moligate/actions/runs?per_page=10"` 按 `head_branch == <tag>` 看 status/conclusion。
- 部署脚本 `/root/deploy-moligate.sh <tag> <sha>`：快照 compose → pull → 校验镜像 revision → sed tag → `up -d --no-deps new-api` → 等 health。**只动 new-api，不碰 postgres/redis/subpilot**。
- Dockerfile 内 `bun run build`（canvas + rsbuild），前端内嵌进 Go 二进制；验证发版用 `docker exec new-api grep -a -o -F "<关键字>" /new-api | wc -l`，按文件找不到。
- 生产容器的实际端口都在 `127.0.0.1`：new-api `:3000`、sub2api `:18090`、subpilot `:18091`。

## 生产入口：宿主机 nginx（**没有 Caddy**）
- `/etc/nginx/conf.d/`：`moligate.conf`（moligate.com → 3000）、`subpilot.conf`（moligate.gavinteam.store → 18090、pilot.gavinteam.store → 18091）、`gavindev.online.conf`（api.gavinhub.online → 3000）。
- nginx 版本 **1.18**：`listen 443 ssl http2` 的 `http2` 是**监听 socket 级**参数，任意一处写了会让整个 443 都支持 h2。2026-12-09 已把 `gavindev.online.conf` 那行改为 `listen 443 ssl;`，四个域名 ALPN 全部降到 `http/1.1`（备份 `gavindev.online.conf.bak-http1-<stamp>`）。
- 改 nginx 后必须 `nginx -t && nginx -s reload`；验证 `openssl s_client -connect 127.0.0.1:443 -servername <域> -alpn h2,http/1.1 | grep ALPN`。
- 安全：`/etc/nginx/blocklists/moligate-bot-ips.conf`（include 在 moligate.conf），bot 封禁见下。

## 视频创作 / 专属视频账号（video_accounts）
- **上游 Gavin2API 契约（2026-11-10）**：只收 15 个顶层字段 `model/prompt/duration/seconds/aspect_ratio/resolution/quality/generation_mode/audio/watermark/prompt_enhance(string!)/image_url/start_frame_url/end_frame_url/guidances`；旧 `images`/`input_reference`/`reference_videos`/`reference_audios`/`size`/`workflow_id`/`mode` 一律 400。适配器负责翻译。
- **上传走 `/v1/videos/uploads`**；上游素材 URL 带鉴权其生成服务取不到 → 我方返回自建公网地址 `/v1/videos/media/<账号ID.media_id.HMAC(账号密钥)>`（免鉴权、不可枚举），`ServeVideoAccountMedia` 回源转发（支持 Range）。
- **对外契约（v0.3.36+）**：`GET /api/video-creation/catalog`、`POST /api/sd-media/upload`、`POST /v1/videos`、`GET /v1/videos/{id}`、`GET /v1/videos/{id}/content`。入站是旧 CTMOAI 风格，适配器翻译；`prompt` 必填；提交必须带 `Idempotency-Key`（我方与上游都要求，但**上游不去重**）。
- **计费**：上游按人民币；`USDExchangeRate=1`；三模型 CNY 定价（768p 0.115、1080p/cf-2k 0.1725 元/秒）。改价走后台「视频线路→定价」（`billing_pricing`）或分组倍率。
- **授权按「API 密钥所选分组」**：`service.VideoAccountRequestGroups(c)` 是唯一解析入口，catalog/relay/上传都必须走它。`all`/`*`=全部分组；**留空=谁都不可用**。
- **上游地址是账号级 `base_url`**（v0.3.25+）；目录两代字段名都认（旧 `durations_seconds/ratios/max_images/pricing`，新 `durations/aspect_ratios/max_references/supports_start_frame|end_frame/pricing_variants`）。**新字段名被旧解析会读成 0（免费出片）——接新上游必核 `pricing.amount`**。
- **能力元数据是唯一来源**：前端 `lib/video-model-capabilities.ts`；后端 `model/video_model_capability.go` 派生 upstream 不发布的能力（H3 比例→尺寸、首尾帧）。派生只在 `ModelCatalog()` 读取时发生，改规则无需重 sync。
- `max_images/videos/audios` 三态：`-1` 不设限 / `0` 不支持 / 正数精确上限。前端 0 隐藏、正数上限、-1 历史回退（图9/视频3/音频3）。
- 两套上游方言由 `relay/channel/task/ctmoai/adaptor.go` 归一；`supported_endpoint_types` 两个账号不一致（`openai-video` vs `openai`），判定要两者都收。
- **首尾帧两个接入都支持**（v0.3.17+ 全 catalog 默认开启，`SupportsFirstLastFrameOverride` 可覆盖）。⚠️ `supports_first_last_frame` **在 `/v1/models` 里不存在**（只在会话版 `/api/video-creation/catalog` 下发），别拿「网关读不到」当不支持。Seedance 不校验 1–2 张帧数，别拿「没报错」当证据。
- **零成本探测上游**：只有请求期校验安全（无效秒数、超 `max_images`）。**别用不可抓取 URL**——上游不在请求期抓素材，会真建任务。素材上传在解析账号前不触上游（1×1 PNG 打 `POST /api/sd-media/upload`，正确分组 200 / 错误 503）。
- 请求体对齐上游控制台：`{model, prompt, seconds, prompt_enhance:true, aspect_ratio?, size?, images|input_reference?, reference_videos?, reference_audios?, workflow_id?/mode?}`。单图 `input_reference`（仅 H3），多图 `images`。
- **素材上传上限 10/50/30MB**（图/视频/音频），三处一致（`controller/video_account_media.go`、上游控制台、画布 `referenceUploadLimits`）。**音频无时长限制**。
- 价格下发：`canvasVideoModelMetadata` 带 `pricing_mode`/`pricing_amount`/`pricing_currency`（`EffectivePricing()` 含覆盖）；计费走 `helper.VideoAccountPriceHelper`。

## 子应用 web/infinite-canvas（vendored fork）
- 来源 `basketikun/infinite-canvas`，版本记 `NOTICE.md`；**升级用三方合并**（base=旧版、ours=本地、theirs=新版；`git merge-file -p --diff3`）。本地刻意删过 `media-size.ts`/`local-proxy.ts`/`canvas-selection-toolbar.tsx`/`config-local-proxy.tsx`/`use-agent-bridge.ts`。
- 版本号 4 处：`VERSION`、`package.json`、`src/constant/env.ts`+`src/lib/canvas/plugin-runtime.ts` 回退值、`vite.config.ts` 的 `DEFAULT_CANVAS_VERSION`（另 `package-lock.json` 根版本）。
- 测试：`cd web && npm run test:canvas`（配置 `web/vitest.canvas.config.mts`，**该文件用户要求保持未跟踪**）。`prettier --check .` 长期不通过，是既有状态，别批量 `--write`。

## 首页配色（web/src/styles/index.css 654–2314 行）
- 该区间只有 `.home-*` 选择器。⚠️ **有两段 `.home-page`**：前段废弃青绿系，后段（注释 `Reference-aligned light homepage`）生效。首页无暗色变体。
- 必须与后台同色系：白/`#fafafa` 底、`#e5e5e5` 描边、`#0a0a0a` 主文字、`#606060` 次要、主色蓝 `#379ae9`（hover `#2a86dd`，浅 `#d6eafc`/`#e8f3fd`）。调色板在 `theme.css` `:root`。
- **模型族标签点色是语义色，永远别跟主题改**：`#f97316`/`#16a34a`/`#d97706`/`#2563eb`/`#64748b`/`#6b9fb8`/`#8d708f`。

## 后台新增列表页（订单管理页为范例）
- 后端：`model.ListXxxForAdmin(query, *common.PageInfo) (rows,total,err)` → controller 薄封装（`GetPageQuery` + `SetTotal/SetItems`）→ 挂 `xxxAdminRoute`（AdminAuth）。**GORM 方法/参数化 Where，禁裸 SQL**（三种库都要跑）。
- 前端：`features/<x>/{api,types,constants,index.tsx,components}`；路由 `_authenticated/<x>/index.tsx` 里 `beforeLoad` 判 `role < ROLE.ADMIN` → `/403`；侧栏加 `hooks/use-sidebar-data.ts` 管理员组（未进 `URL_TO_CONFIG_MAP` 的 url 默认可见）。
- 表格：`DataTablePage` + `useDataTable({manualPagination:true,...})`；**筛选走 `toolbarProps.customSearch` + `onSearch/onReset/hasAdditionalFilters`**（点搜索才查）。⚠️ 未传 `columnFilters` 老代码会崩（已修）。
- 时间范围用 `@/components/compact-date-time-range-picker`（Date→unix 秒前端换算，接口只收秒）。
- 新建页面必须**真实渲染验证**（临时二进制 + 全新 SQLite + `/api/setup` 建管理员 + `new_api_refresh` cookie 到无头 Chrome）。
- **提交时显式列路径，别 `git add -A`**（会卷进 `web/vitest.canvas.config.mts`）。

## 订阅套餐（subscription_plans）
- **模型访问是购买时快照**（`user_subscriptions.included_models`，非空即白名单）。v0.3.23+：改套餐自动把**新增模型**追加进有效订阅（只加不减）。写 `serializer:json` 列必须 `common.Marshal` 成字符串再写。
- **一致性铁律**：`included_models` 只能写「在该套餐 `applicable_groups` 内有可用 ability 的模型」。写多了=虚假承诺；清单里模型不在分组 → 调用不命中套餐（静默走钱包）。
- 字段语义：`total/daily/weekly/monthly` = **0 表示不限**（危险值）。生图套餐靠 `bonus_resources[].resource_type="image_count"` 授权；生图套餐 `total` 是占位值 `1`，任何读这些字段的 UI 都要特判（`QUOTA_PLACEHOLDER_LIMIT=1` + `isImagePackage()`）。**别改成 0**。
- **开卖三件套**：`sale_enabled=true` + 清空 `badge_text` + 确认 `included_models`/`applicable_groups`。`plan.IsPurchasable()` = enabled && sale_enabled。
- `allow_wallet_overflow` 是**购买快照**，改套餐只影响新购买。
- 未知 `model_family` 无法保存（`EffectiveBillingRatio()` 回落 0 → 报错要求填倍率）；Grok 35-39 草稿即因此。
- **改套餐必须走管理端 API**（只有它 `InvalidateSubscriptionPlanCache`）：`GET /api/subscription/admin/plans` → `PUT .../plans/:id`（载荷 `{"plan": <整份>}`，全字段覆盖，必须回填）。`PATCH` 只能切 enabled。
- 管理端鉴权：PAT = `users.access_token`（role>=100），`Authorization: Bearer <pat>` 直连 `127.0.0.1:3000`。
- 支付：`PayAddress=https://zpayz.cn`、`EpayId`/`EpayKey`、`PayMethods=[微信/wxpay]`、`compliance_confirmed=true`；用户级看 `users.top_up_enabled`；`Price=1`、`QuotaPerUnit=500000`。
- 下单零成本验证：`POST /api/subscription/epay/pay {plan_id,payment_method:"wxpay"}` → 200 返回收银台 URL（可付款前中止）；测完把测试订单置 `expired`。
- 现状：35 套餐已开卖（id 10-34、40-49），Grok 35-39 未开卖；生图 40-44 GPT Image（0.1 元/张）、45-49 香蕉（0.15，旗舰 0.12）。

## 分级计费表达式（billing_setting.billing_expr）
- 变量只有 `p/c/cr/cc/cc1h/len/img/img_o/ai/ao/tier/param/header/has/hour/minute/weekday/month/day/max/min/abs/ceil/floor`。**没有 `cc12h`**（历史上写它导致 `<nil> * int`）。
- **未定义变量不会编译失败，是运行时报错**。排查：导出 expr 到 `/tmp/exprs.json`，临时测试调 `billing_setting.SmokeTestExpr` 逐条跑（`-count=1`）。
- **v0.3.37 起保存时逐条 smoke test**，失败 400 并点名模型（`controller/option.go#validateBillingExprOption`）。
- 12h 缓存写入（OpenAI）在 Go 侧有独立倍率 `CacheCreation12hRatio`，表达式变量里没有对应项。

## 风控 / bot 治理
- `/root/bot-guard.py` + `/etc/cron.d/bot-guard`（每 10 分钟）：规则 A=IP 黑名单、B=英文人名+同 IP 24h ≥2 账号、C=英文人名+10 分钟 ≥3 注册。封禁走管理接口并扩充 `/etc/nginx/blocklists/moligate-bot-ips.conf`。日志 `/root/bot-guard.log`。
- 「英文人名」不能单独当依据（老用户误命中率高）。
- 历史：2026-11-03 清理 444 个脚本账号（426 个来自 90 IP），封 89 IP。注册入口无 turnstile、注册即送 $0.3。

## s10（s10.neogate.io / 38.58.58.123，v0.2.33）
- `/root/new-api` 的 `new-api` 容器；**别碰同机 newapi2 与 neogate 三件套**。无管理员 access_token，改配置只能「SQL 写回 + docker restart new-api」（约 6s）。
- 2026-11-19 已修 `gpt-6.2-*` 的 `cc12h` 表达式（备份 `/tmp/s10_billing_expr.bak.json`）。
- 其 GPT 渠道 id=17 → `moligate.gavinteam.store` = 生产机 sub2api（127.0.0.1:18090）账号池；该池账号 403，`no available OpenAI accounts supporting model: gpt-6.2-astra` → s10 的 gpt-6.x 仍 502（**待补/换 OpenAI 账号**）。
