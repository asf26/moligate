# gpt-6.2 定价报错：原因与修复（2026-11-19）

## 结论

`gpt-6.2-sol` 与 `gpt-6.2-astra` 的**分级计费表达式**里用了引擎不支持的变量 `cc12h`，运行时报：

```
expr run error: invalid operation: <nil> * int
```

因为表达式引擎允许未定义变量通过编译，`cc12h` 在运行时是 `nil`，`nil * 20` 直接抛错 → 计费失败、调用报错。

**已修复**：删掉两条表达式里的 `cc12h` 项（引擎只有 `cc1h`，且平台并不区分「12h 缓存」这个 token 桶）。
**已上线保存校验**（v0.3.37）：以后再存跑不通的表达式会被直接拒绝，并指出是哪个模型、错在第几个字符。

## 证据链

1. `billing_setting.billing_expr` 里共 58 条表达式，仅这两条命中 `cc12h`；
2. 用引擎的 `SmokeTestExpr` 把 58 条全部跑一遍 → **只有这两条失败**，报错位置 `1:67` / `1:68`（正是 `cc12h * N` 处）；
3. 修复后重跑 → **58 条全部通过**；
4. 真调 `gpt-6.2-sol`（`/v1/chat/completions`）→ **HTTP 200**，回复正常，日志 `billing_mode=tiered_expr`、`quota=77` 正常扣费。

## 修了什么

| 项 | 内容 |
|---|---|
| 数据 | `gpt-6.2-sol`: 去掉 `+ cc12h * 5` / `+ cc12h * 10`；`gpt-6.2-astra`: 去掉 `+ cc12h * 20` / `+ cc12h * 40` |
| 代码 | `controller/option.go`：保存 `billing_setting.billing_expr` 时对每条表达式跑 `SmokeTestExpr`，失败则拒绝并列出模型名 |
| 版本 | **v0.3.37**（已部署，内外一致、healthy、0 错误） |

修复后的表达式：

```
gpt-6.2-sol  : len <= 272000 ? tier("0_272k", p * 2 + cr * 0.1 + cc * 2.5 + c * 10)
                            : tier("272k_plus", p * 4 + cr * 0.2 + cc * 5 + c * 15)
gpt-6.2-astra: len <= 272000 ? tier("0_272k", p * 8 + cr * 0.4 + cc * 10 + c * 40)
                            : tier("272k_plus", p * 16 + cr * 0.8 + cc * 20 + c * 60)
```

## 保存校验的实际效果

提交一条含 `cc12h` 的配置，现在会直接返回（实测）：

```
success=false
以下模型的计费表达式无法运行，请修正后再保存：
gpt-6.2-sol：vector {p=0, c=0}: run failed: expr run error: invalid operation: <nil> * int (1:46)
 | len <= 272000 ? tier("0_272k", p * 2 + cc12h * 5) : tier("272k_plus", p * 4)
 | .............................................^
```

## 表达式可用变量（备忘）

`p` 输入、`c` 输出、`cr` 缓存读、`cc` 缓存写、**`cc1h`** 1 小时缓存写、`len` 上下文长度、`img`/`img_o`/`ai`/`ao` 图像与音频、`tier(name, value)` 分档、`param(...)`/`header(...)`/`has(...)`、`hour/minute/weekday/month/day`、`max/min/abs/ceil/floor`。

**没有 `cc12h`**。如果需要按「12 小时缓存」单独计价，得先在引擎里加一个 token 桶（平台当前拿不到这个维度），那是功能开发，不是配置能解决的。

## 影响范围

- 近 3 天 `gpt-6.2*` **没有任何真实调用记录**，所以没有用户被误扣或误报；
- 报错发生在「保存时的校验提示 / 调用或渠道测试该模型」时。
