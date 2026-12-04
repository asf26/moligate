# 脚本注册：最新一批排查 + 每 10 分钟自动封禁（2026-11-03）

## 一、最新注册检查：仍在批量注册

13:39 封 IP 之后，13:43–13:50 又注册 **8 个**，特征完全一致：

| ID | 用户名 | 邮箱 | 时间 | IP |
|---|---|---|---|---|
| 1040 | EmilyPatel | diegomo669@gmail.com | 13:43:45 | 161.114.14.18 + 8.219.150.152 |
| 1041 | JuanJohnson2003 | donotreply12343@gmail.com | 13:43:58 | 103.82.30.127 + 8.219.150.152 |
| 1042 | AaronLewis1989 | deepaksharma979821@gmail.com | 13:43:58 | 103.82.30.125 + 8.219.150.152 |
| 1043 | JustinEdwards | doriantestaz23@gmail.com | 13:44:28 | 140.238.243.61 + 8.219.150.152 |
| 1044 | ScarlettCastillo70 | smartparkingsystemv1@gmail.com | 13:49:22 | 129.146.108.85 + 8.219.150.152 |
| 1045 | AriaGarcia70 | shravani772004@gmail.com | 13:49:32 | 8.219.150.152 |
| 1046 | AndrewEvans1989 | statiofy@gmail.com | 13:49:47 | 193.25.215.182 + 8.219.150.152 |
| 1047 | PhilipLee803 | smartstockproject11@gmail.com | 13:50:01 | 45.82.15.13 + 8.219.150.152 |

**为什么封了 IP 还能注册？** 关键发现：这些请求**根本没走 nginx**——`new-api` 容器的 3000 端口以 `0.0.0.0:3000` 暴露在公网，机器人直接连 `http://<服务器IP>:3000` 绕过所有 nginx 规则（同时也绕过了 TLS）。

**已修**：docker-compose 端口改为 `127.0.0.1:3000:3000` 并重建容器（外部直连现在不通），黑名单同时挂到 `moligate.com` 和 `api.gavinhub.online` 两个站点。8 个账号已全部封禁（status=2）。

## 二、自动任务（已上线）

**位置**：服务器 `/root/bot-guard.py` + `/etc/cron.d/bot-guard`，**每 10 分钟**运行一次（`*/10 * * * *`）。

**判定规则**（同时满足「无充值记录、非管理员、状态正常」才处理）：

| 规则 | 条件 |
|---|---|
| A | 注册/登录 IP 已在 nginx 黑名单里 |
| B | 用户名是「英文人名(+数字)」**且**该 IP 近 24h 注册过 ≥2 个账号 |
| C | 用户名是「英文人名(+数字)」**且**近 10 分钟全站注册 ≥3 个（批量突发） |

**为什么不用「英文人名」单独判定**：10-01 之前的老用户里有 **7 个**命中该模式，其中 3 个是重度用户（用量 55 万～5700 万），单靠命名会误伤 → 必须叠加 IP 共用/批量突发。

**命中后**：
1. 走管理端接口封禁（同步缓存 + 审计日志）；
2. 反向扩充 IP 黑名单：某 IP 上「被封账号 ≥2 且没有任何正常用户」才加入，然后 `nginx -t` + reload；
3. 追加日志到 `/root/bot-guard.log`；「只命中命名、证据不足」的会记一行供人工复核。

**容错**：扫描窗口跟随 `/root/bot-guard.state`（上次成功运行时间），cron 停摆后能补扫（上限 6 小时）；日志超 5MB 自动截断。

**已验证**：
- dry-run：准确列出 8 个待封账号及命中理由（多证据叠加）
- 正式运行：8/8 封禁成功
- cron 实测在 **14:00:04** 正常触发并写日志

## 三、还需要你决定的（治本）

1. **开启 Turnstile**：`/api/status` 显示 `turnstile_check = false`、`turnstile_site_key` 为空 —— 注册页目前**没有任何人机校验**，这是根因。
2. **注册频率限制**：当前只有全局 `CriticalRateLimit`，建议加「每 IP 每小时 N 个」。
3. **注册赠送 $0.3**：可改为验证邮箱/手机后发放，或取消。
4. 8 个账号已封（未删）；如需连历史 444 个一起**删除**，说一声。

## 运维备忘

- 查看运行情况：`tail -f /root/bot-guard.log`
- 手动跑一次：`python3 /root/bot-guard.py`（加 `--dry-run` 只看不封）
- 临时停用：`mv /etc/cron.d/bot-guard /root/bot-guard.cron.bak`
- 解封某 IP：删 `/etc/nginx/blocklists/moligate-bot-ips.conf` 对应行 → `nginx -t && systemctl reload nginx`
- 解封某账号：后台用户管理里启用即可
