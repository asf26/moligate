# 订阅模型快照问题：排查 + 修复（2026-10-03，v0.3.23）

## 结论

1. **原因**：订阅的「可用模型清单」在**购买瞬间快照**进用户订阅记录。10-01 给套餐加的新模型**只对新购买生效**，老订阅的快照里没有 → 用新模型时不算订阅、走钱包扣费。
2. **现在已修**：
   - 数据补丁：3 个有效订阅的快照已补上新模型（GPT 5→11、国产 13→16），**立即生效**（订阅运行时每请求直读库，无缓存）。
   - 代码（v0.3.23 已上线）：**管理员给套餐加模型时，自动把新增模型追加到该套餐所有有效订阅**——只加不减，无需发版人工干预。

## 个案（用户 574）

- 09-29 买的 GPT 入门版，订阅额度 1.5 亿、只用 0.15%，有效期内；
- 快照模型清单 = 购买时的 5 个（无 gpt-6 系）；
- 调用 `gpt-6.1-sol` 92 次，全部 `billing_source=wallet`（合计 136,304 额度 ≈ $0.27），订阅额度没扣 —— 与用户反馈一致。

## 根因（代码位置）

- `model/subscription.go#subscriptionModelMatches`：订阅命中先看 `IncludedModels` **白名单**（精确或 `-`/`/` 前缀匹配），清单非空时**不再回退**到模型族匹配；
- `UserSubscription.IncludedModels` 的注释即写明「snapshots from the purchased plan」，购买时由 `CapturePlanSnapshot`/创建订阅时复制；
- 运行时 `PreConsumeUserSubscriptionWithResourceAndPricing` 直接查库（`status='active' AND end_time > now`），**无缓存**。

## 数据补丁（已执行，幂等脚本 `/tmp/fix_subs.py`）

| 订阅 | 用户 | 套餐 | 变化 |
|---|---|---|---|
| 46 | 86 | 国产模型 入门版 | 13 → 16（+qwen3.7-max、qwen3.8-max、qwen3.8-flash） |
| 48 | 56 | GPT 入门版 | 5 → 11（+gpt-5.3-codex-spark、gpt-5.6、gpt-6-astra/-luna/-sol、gpt-6.1-sol） |
| 49 | 574 | GPT 入门版 | 同上 |

## 代码变更（`8bd474e6e`）

- `model.SubscriptionPlanAddedModels(previous, updated)`：只算**新增**模型（移除不处理——已购用户不因套餐删模型而失去使用权）；
- `model.ExtendActiveSubscriptionsWithPlanModels(planId, added)`：把新增追加到该套餐所有有效订阅（跳过无快照的模型族订阅；返回扩展条数）；
- `controller.AdminUpdateSubscriptionPlan`：套餐保存后用旧/新清单求差并调用同步，失败只记日志、不影响套餐 saves；
- 单测 2 项（新增判定 + 只扩展有效订阅/幂等）。

## 验证

- **端到端**（临时实例 + 真调管理接口）：建套餐 1 个模型 → 种有效订阅 → 管理接口加 2 个模型 → 订阅快照自动变 3 个 ✓；重复保存不变 ✓；
- 线上：v0.3.23 内外一致、5 分钟 0 错误、二进制含新逻辑、3 个订阅快照仍为 16/11/11、对外 200。

## 回滚

```bash
rm -f /root/new-api/docker-compose.yml && mv /root/new-api/docker-compose.yml.rollback-v0.3.22-<STAMP> /root/new-api/docker-compose.yml && cd /root/new-api && docker compose up -d --no-deps new-api
```

## 说明

- 用户 574 已产生的那 92 次钱包扣费（≈ $0.27）**未退补**——如需补偿，可从钱包余额补回订阅额度或现金，属运营决定。
- 「只加不减」是刻意选择：套餐里删掉一个模型，已购用户仍可继续用（避免平台单方面缩小已购权益）。
