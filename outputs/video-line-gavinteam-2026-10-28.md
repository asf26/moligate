# 接入视频线路：cdn.gavinteam.online（2026-10-28）

## 结论

线路已接入并**启用**：`id=3`「Gavin 视频线路」，上游 `https://cdn.gavinteam.online`，授权分组 `all`（所有 API 密钥分组可用），同步到 **8 个 MiniMax H3 模型**，价格 USD/秒 **0.046 ~ 0.2645**（按分辨率分档）。

| 模型 | 分辨率 | 上游价（USD/秒） | 时长 | 参考素材（图/视频/音频） |
|---|---|---|---|---|
| minimax-h3-quantized-768p | 768p | 0.046 | 4–10s | 4 / 0 / 0 |
| minimax-h3-original-768p | 768p | 0.115 | 4–15s | 9 / 3 / 3 |
| minimax-h3-comic-768p | 768p | 0.1495 | 4–15s | 9 / 3 / 3 |
| minimax-h3-original-1080p | 1080p | 0.1725 | 4–15s | 9 / 3 / 3 |
| minimax-h3-original-cf-2k | 2K | 0.1725 | 4–15s | 9 / 3 / 3 |
| minimax-h3-comic-cf-2k | 2K | 0.2185 | 4–15s | 9 / 3 / 3 |
| minimax-h3-original-cf-4k | 4K | 0.2185 | 4–15s | 9 / 3 / 3 |
| minimax-h3-comic-cf-4k | 4K | 0.2645 | 4–15s | 9 / 3 / 3 |

全部支持首尾帧、8 种比例。

## 为什么不是「填个地址就行」——改了 3 处

1. **上游地址原本写死**（`VideoAccountBaseURL = video.ctmoai.com`，管理接口拒绝其它地址，后台弹窗只读且保存时强塞默认值）。
   → 改为**账号级 `base_url`**（空值回落默认），校验只接受「域名 + http(s)」（路径由网关拼接，防注入），目录同步 / 中继 / 后台表单全链路跟随。
2. **上游是新版目录字段**（`durations`、`aspect_ratios`、`max_references`、`supports_start_frame/end_frame`、`pricing_variants`），旧解析只认 `durations_seconds/ratios/pricing…`。
   → 后果很严重：**价格同步成 0（等于免费）**、时长/比例/素材上限全部丢失。已兼容两版；`pricing_variants` 按模型分辨率匹配对应档位。
3. **提交必须带 `Idempotency-Key`**（缺了返回 400 IDEMPOTENCY_KEY_INVALID）。
   → 中继已带上该头，取值用中继请求 ID（一次客户端调用一个键，重试不会建两个任务）。

## 验证

- 目录同步：8 个模型的价格 / 时长 / 比例 / 参考素材上限 / 首尾帧全部正确（见上表）。
- 上游契约探测（**零成本**）：`POST /v1/videos` 带幂等头 + 非法秒数(3) → **422 VIDEO_OPTION_UNSUPPORTED**（请求期拒绝），说明请求体与幂等头已被接受，不会建任务。
- 线上：v0.3.27 内外一致、5 分钟 0 错误、账号 status=1、base_url 正确、模型数 8、幂等头逻辑在镜像内。

## 需要注意

1. **上游当前视频容量已满**：探测返回 `429 VIDEO_CAPACITY_EXHAUSTED`（"video capacity is temporarily exhausted"）——这是对方侧的临时状态，不影响配置，等它恢复即可；期间调用会原样返回 429。
2. **计费口径**：默认按上游价（USD/秒）× 密钥分组倍率收取，即成本价直通。要加价零售，在后台「视频线路 → 定价」给模型设定价（billing override，CNY/USD 均可），设定后以覆盖价为准。
3. 授权分组现在是 `all`（所有密钥分组都能用这条线路）；想只给某些分组，改线路的「分组」即可。

## 版本

v0.3.25（账号级 base_url）→ v0.3.26（新版目录字段）→ v0.3.27（幂等头），三次均 revision 校验通过、健康。
