# 新模型并入套餐（2026-10-01）

## 结论先行

25 个在售套餐的「包含模型」清单已按新上模型更新完毕，**25 条全部写入成功**；顺带清掉了 Gemini 套餐里 **5 个已下线的幽灵模型**（平台已无对应渠道，套餐却在卖）。现在所有在售套餐清单里的模型 **100% 有实际渠道可调**（幽灵合计 0）。

## 各家族变化（每档 5 个套餐，同档一致）

| 家族 | 加入的新模型 | 清单数量 |
|---|---|---|
| **CC Max** | `claude-fable-5`、`claude-fable-5-1`、`claude-opus-5-5` | 7 → **10** |
| **Kiro Claude** | `claude-fable-5` | 6 → **7** |
| **GPT** | `gpt-6-sol`、`gpt-6-luna`、`gpt-6-astra`、`gpt-6.1-sol`、`gpt-5.6`、`gpt-5.3-codex-spark` | 5 → **11** |
| **Gemini** | `gemini-3.5/3.6/3.7/3.8-flash`（并删除 5 个已下线模型） | 6 → **5**（全是真模型） |
| **国产模型** | `qwen3.7-max`、`qwen3.8-max`、`qwen3.8-flash` | 13 → **16** |
| 生图（GPT Image / 香蕉） | 无新增 | 3 / 2 不变 |

**删除的 Gemini 幽灵**：`gemini-2.0-flash`、`gemini-2.5-flash`、`gemini-2.5-pro`、`gemini-3-flash-preview`、`gemini-3-pro-preview` —— 上游 gemini 渠道（#56）整批换成了 3.5–3.8-flash，旧模型全平台已无渠道（用户调不通），继续挂在套餐里属于虚假承诺。

## 判定「新上模型」的依据（三处交叉核对）

1. 渠道模型列表（新模型出现在 cc max #58 / moligate-kiro #54 / moligate-plus #52 / moligate-pro #53 / gemini #56 / guomo #57,61 的 models 里）；
2. 计费配置：`billing_setting.billing_mode` / `billing_expr`（tiered_expr）里有 `gpt-6-*`、`claude-opus-5-5`、`gemini-3.5~3.8-flash`；
3. 传统价格表 `ModelRatio` 里有 `claude-fable-5(-1)`、`gpt-5.6`、`gpt-5.3-codex-spark`、`qwen3.7-max`、`qwen3.8-max/-flash`。
三者一致 → 是正式在售模型，才写入套餐。

**刻意没加**（内部变体，用户不需要单独选）：带日期后缀（`claude-haiku-4-5-20251001`、`claude-opus-4-5-20251101`、`claude-sonnet-4-5-20250929`）、`-thinking`、`-openai-compact`、`Codex Auto Review` / `codex-auto-review`。

## 未改动（明确说明）

- 套餐**价格**、额度（total/daily/weekly/monthly）、`applicable_groups`、`billing_ratio`、生图授权 `bonus_resources` —— 全部未动。
- 已有订阅不受影响：套餐清单在**购买时快照**进 `user_subscriptions`，本次只影响之后的购买。
- 写入走管理端 API（`PUT /api/subscription/admin/plans/<id>` 全字段回填），会自动失效套餐缓存；改完再跑一次预案显示 **0 个套餐**（幂等，无遗漏）。

## 验证

- 管理端 & 用户侧公开接口复核：CC Max 10 / Kiro 7 / GPT 11 / Gemini 5 / 国产 16，幽灵合计 **0**
- 写入后 15 分钟内 `panic|fatal|level=error` 计数 **0**

## 遗留项

**需要你决定**
1. `deepseek-v4-flash-vision-exp`（实验性视觉模型，已有渠道和计费）**没有加进国产套餐** —— 名字带 exp，担心随时撤；要加的话一条命令即可，说一声。

**建议关注**
2. 已配价格但**还没有渠道**的模型：`claude-sonnet-5-5`、`qwen3.7-plus` —— 接上渠道后记得告诉我，我补进对应套餐。
3. 前端模型族兜底清单（`web/src/features/subscriptions/lib/model-family.ts`）里还有过期条目（如 `gpt-5.6-luna` 实际已不存在，新模型也不在其中）。它只在「套餐未配置清单」时兜底，当前不影响展示；建议下次发版顺手刷新。
4. 停用套餐（Grok 1-9 天卡/日卡、35-39 Grok 系列）仍是 `enabled=false` 且分组为空，未动。
