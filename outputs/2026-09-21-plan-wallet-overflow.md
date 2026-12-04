# 套餐「额度用尽后允许使用钱包余额」全量开启（2026-09-21）

## 改了什么

管理端抽屉里的开关 `额度用尽后允许使用钱包余额`（字段 `allow_wallet_overflow`）：

| | 改前 | 改后 |
|---|---|---|
| 35 个在售套餐（id 10-34、40-49） | false（额度用尽直接报错） | **true（回落到钱包余额继续用）** |
| Grok 草稿（35-39） | false | false（保存被服务端拒绝，见下） |
| 历史套餐（1-9，均已下架） | true | true（未动） |

改动方式：管理端 API `PUT /api/subscription/admin/plans/:id`（先 GET 回填整份 plan 再改这一个字段），**35 个全部 success**，缓存已失效，无需发版。

**未改动**：价格、总额度 / 日周月限额、授权分组、模型清单、角标、`allow_balance_pay`（余额支付仍是关的）—— 已抽样核对（10/12/20/25/30/45/49）。
**公开接口**：仍是 35 个套餐、全部可售。

## 语义提醒：这是「购买快照」，不是实时读套餐

购买时套餐的该字段被复制进 `user_subscriptions.allow_wallet_overflow`，运行时只看快照
（`UserActiveSubscriptionsAllowWalletOverflowForModel`：只要有任一条「能服务该模型」的活跃订阅为 false，就阻止钱包回落）。

→ **本次改动只影响之后的购买**。已购买的不变。

## 已生效客户订阅（yaoyingjie）也一并打开 ✅

用户确认「yaoyingjie 需要打开」，已执行（2026-09-21 06:49，服务器时间）：

```sql
UPDATE user_subscriptions SET allow_wallet_overflow = true, updated_at = <now>
WHERE user_id = 86 AND status = 'active' AND end_time > <now> AND allow_wallet_overflow = false;
-- → UPDATE 1
```

- 订阅 `sub_id=46`（套餐 30「国产模型 入门版」，2026-09-21 06:26 购买，2026-10-21 到期）：`false → true`
- **运行时判据复核**：`SELECT count(*) FROM user_subscriptions WHERE user_id=86 AND status='active' AND end_time>now() AND allow_wallet_overflow=false` → **0**（0 = 允许回落到钱包）
- 权益字段未被触碰：额度 1,258,557/150,000,000、日/周/月 15M/52.5M/150M、ratio 1.0、分组 `["国产模型"]`、模型数 13、赠送资源 `[]`
- 该用户只有这 1 条订阅，无其他需处理的行

### 顺带核到的用量情况（一切正常，但有个实用提醒）

- 客户正在活跃使用：47 分钟内 250 次请求，模型 `DeepSeek-V4.1-Flash`，实际消耗约 1.47M quota（≈ $2.9 / $300 额度）
- 期间 `amount_used` 从 2,535,649 降到 1,258,557，差额对得上：一笔 **1,703,339 的预扣被全额退回**（某次请求失败，`subscription_pre_consume_records` 里 status=refunded）＋之后新增约 426k → 2,535,649 − 1,703,339 + 426,247 = 1,258,557 ✅ 不是账目异常
- **实用提醒（与本次打开的回落相关）**：他每发一次请求会**预扣约 1.75M quota ≈ $3.49**（客户端 `max_tokens` 很大，先按上限预扣、响应后立刻按实际结算退回，实际每次只花 5–11k）。而他的钱包余额只有 **$2.51**。所以：
  - 套餐额度/日限额用尽时，网关会转去钱包并**同样按 $3.49 预扣** → 余额不足 $3.49 时请求会直接报「余额不足」
  - 建议让该客户**充值到 $5–10 以上**，回落才能平滑接上；否则打开开关也仍会在边界上报错


## 为什么 Grok 那 5 个没改成

管理端保存被拒：`该模型系列没有默认扣费倍率，请填写大于0的套餐固定扣费倍率`。
原因：`EffectiveBillingRatio()` 只认 ccmax / kiro-claude / gpt / gemini / chinese / gpt-image / banana 七族，`grok` 回落 0，而保存校验要求 `billing_ratio > 0`。
即：**要卖 Grok 必须先给它定一个固定扣费倍率**（另外 `GroupRatio` 里也还没有 grok 分组、没有渠道）。这 5 个套餐目前是下架草稿，开关保持 false 无影响。

## 复核

- 脚本：服务器 `/tmp/eo.py`（不带参数 = dry-run，只打印差异；`--apply` 才写）
- 抽查：`SELECT id, allow_wallet_overflow FROM subscription_plans WHERE enabled=true` → 35/35 为 true，`enabled=true AND allow_wallet_overflow=false` 为 0
