package service

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

// LogTaskConsumption 记录任务消费日志和统计信息（仅记录，不涉及实际扣费）。
// 实际扣费已由 BillingSession（PreConsumeBilling + SettleBilling）完成。
func LogTaskConsumption(c *gin.Context, info *relaycommon.RelayInfo, tasks ...*model.Task) {
	var task *model.Task
	if len(tasks) > 0 {
		task = tasks[0]
	}
	tokenName := c.GetString("token_name")
	logContent := []*common.Message{common.NewMessage("Action {{action}}", map[string]any{"action": info.Action})}
	// 支持任务仅按次计费
	if common.StringsContains(constant.TaskPricePatches, info.OriginModelName) {
		logContent = append(logContent, common.NewMessage("Billed per request"))
	} else {
		var contents []string
		if otherRatios := info.PriceData.OtherRatios(); len(otherRatios) > 0 {
			for key, ra := range otherRatios {
				if 1.0 != ra {
					contents = append(contents, fmt.Sprintf("%s: %.2f", key, ra))
				}
			}
		}
		if snap := info.TieredBillingSnapshot; snap != nil {
			for key, value := range snap.UsageFacts {
				contents = append(contents, fmt.Sprintf("%s: %v", key, value))
			}
		}
		if len(contents) > 0 {
			logContent = append(logContent, common.NewMessage("Billing parameters: {{params}}", map[string]any{"params": strings.Join(contents, ", ")}))
		}
	}

	other := make(map[string]interface{})
	if task != nil {
		// 任务诊断（含插件审计与 root 视图）与差额/退款日志共用同一套字段。
		maps.Copy(other, taskBillingOther(task))
	}
	other["is_task"] = true
	other["request_path"] = c.Request.URL.Path
	if taskDeliveredInline(c, task) {
		other["task_sync"] = true
	}
	other["model_price"] = info.PriceData.ModelPrice
	if info.PriceData.ModelRatio > 0 {
		other["model_ratio"] = info.PriceData.ModelRatio
	}
	other["group_ratio"] = info.PriceData.GroupRatioInfo.GroupRatio
	if info.VideoAccount != nil {
		other["video_account_id"] = info.VideoAccount.ID
		other["video_account_name"] = info.VideoAccount.Name
	}
	if info.PriceData.GroupRatioInfo.HasSpecialRatio {
		other["user_group_ratio"] = info.PriceData.GroupRatioInfo.GroupSpecialRatio
	}
	if info.IsModelMapped {
		other["is_model_mapped"] = true
		other["upstream_model_name"] = info.UpstreamModelName
	}
	if snap := info.TieredBillingSnapshot; snap != nil {
		other["billing_mode"] = "tiered_expr"
		other["expr_b64"] = base64.StdEncoding.EncodeToString([]byte(snap.ExprString))
		other["matched_tier"] = snap.EstimatedTier
		if len(snap.UsageFacts) > 0 {
			other["usage_facts"] = snap.UsageFacts
		}
		if count, ok := snap.UsageFacts["image_count"].(float64); ok {
			other["image_count"] = int(count)
		}
	} else if count, ok := info.PriceData.OtherRatios()["image_count"]; ok {
		other["image_count"] = int(count)
	}
	attachQuotaSaturation(c, info, other)
	if len(info.RequestPluginRecord) > 0 {
		// 用户侧只看改了什么；实例 ID、规则 ID 留在 admin_info。
		other["request_plugins"] = relaycommon.CapRequestPluginRecord(slices.Clone(info.RequestPluginRecord))
	}
	if len(info.RequestPluginSteps) > 0 {
		adminInfo, _ := other["admin_info"].(map[string]any)
		if adminInfo == nil {
			adminInfo = map[string]any{}
			other["admin_info"] = adminInfo
		}
		adminInfo["request_plugins"] = info.RequestPluginSteps
	}

	model.RecordConsumeLog(c, info.UserId, model.RecordConsumeLogParams{
		ChannelId: info.ChannelId,
		ModelName: info.OriginModelName,
		TokenName: tokenName,
		Quota:     info.PriceData.Quota,
		Content:   logContent,
		TokenId:   info.TokenId,
		Group:     info.UsingGroup,
		Other:     LogOtherFromMap(other),
	})
	model.UpdateUserUsedQuotaAndRequestCount(info.UserId, info.PriceData.Quota)
	model.UpdateChannelUsedQuota(info.ChannelId, info.PriceData.Quota)
}

// ---------------------------------------------------------------------------
// 异步任务计费辅助函数
// ---------------------------------------------------------------------------

// resolveTokenKey 通过 TokenId 运行时获取令牌 Key（用于 Redis 缓存操作）。
// 如果令牌已被删除或查询失败，返回空字符串。
func resolveTokenKey(ctx context.Context, tokenId int, taskID string) string {
	token, err := model.GetTokenById(tokenId)
	if err != nil {
		logger.LogWarn(ctx, fmt.Sprintf("获取令牌 key 失败 (tokenId=%d, task=%s): %s", tokenId, taskID, err.Error()))
		return ""
	}
	return token.Key
}

// taskIsSubscription 判断任务是否通过订阅计费。
func taskIsSubscription(task *model.Task) bool {
	return task != nil && task.PrivateData.BillingSource == BillingSourceSubscription && task.PrivateData.SubscriptionId > 0
}

// taskAdjustFunding 调整任务的资金来源（钱包或订阅），delta > 0 表示扣费，delta < 0 表示退还。
func taskAdjustFunding(task *model.Task, delta int) error {
	if taskIsSubscription(task) {
		if task.PrivateData.SubscriptionResourceKey != "" {
			if task.PrivateData.SubscriptionResourceType == model.SubscriptionResourceTypeImageCount {
				// Image grants are consumed once, by generation count, at submit time.
				// Quota-price reconciliation must not reinterpret its delta as images.
				return nil
			}
			return model.PostConsumeUserSubscriptionResourceDelta(
				task.PrivateData.SubscriptionId,
				task.PrivateData.SubscriptionResourceKey,
				task.PrivateData.SubscriptionResourceType,
				int64(delta),
			)
		}
		return model.PostConsumeUserSubscriptionDelta(task.PrivateData.SubscriptionId, int64(delta))
	}
	if delta > 0 {
		return model.DecreaseUserQuota(task.UserId, delta, false)
	}
	return model.IncreaseUserQuota(task.UserId, -delta, false)
}

func taskRefundFunding(task *model.Task, quota int) error {
	if taskIsSubscription(task) &&
		task.PrivateData.SubscriptionResourceKey != "" &&
		task.PrivateData.SubscriptionResourceType == model.SubscriptionResourceTypeImageCount {
		amount := task.PrivateData.SubscriptionResourceAmount
		if amount <= 0 {
			return errors.New("missing subscription image resource amount")
		}
		return model.PostConsumeUserSubscriptionResourceDelta(
			task.PrivateData.SubscriptionId,
			task.PrivateData.SubscriptionResourceKey,
			task.PrivateData.SubscriptionResourceType,
			-amount,
		)
	}
	return taskAdjustFunding(task, -quota)
}

// taskAdjustTokenQuota 调整任务的令牌额度，delta > 0 表示扣费，delta < 0 表示退还。
// 需要通过 resolveTokenKey 运行时获取 key（不从 PrivateData 中读取）。
func taskAdjustTokenQuota(ctx context.Context, task *model.Task, delta int) {
	if task.PrivateData.TokenId <= 0 || delta == 0 {
		return
	}
	tokenKey := resolveTokenKey(ctx, task.PrivateData.TokenId, task.TaskID)
	if tokenKey == "" {
		return
	}
	var err error
	if delta > 0 {
		err = model.DecreaseTokenQuota(task.PrivateData.TokenId, tokenKey, delta)
	} else {
		err = model.IncreaseTokenQuota(task.PrivateData.TokenId, tokenKey, -delta)
	}
	if err != nil {
		logger.LogWarn(ctx, fmt.Sprintf("调整令牌额度失败 (delta=%d, task=%s): %s", delta, task.TaskID, err.Error()))
	}
}

// taskBillingOther 从 task 的 BillingContext 构建日志 Other 字段。
func taskBillingOther(task *model.Task) map[string]interface{} {
	other := make(map[string]interface{})
	if task != nil && task.VideoAccountId > 0 {
		other["video_account_id"] = task.VideoAccountId
	}
	if task != nil && task.PrivateData.SubscriptionResourceKey != "" {
		other["subscription_resource_key"] = task.PrivateData.SubscriptionResourceKey
		other["subscription_resource_type"] = task.PrivateData.SubscriptionResourceType
		other["subscription_resource_amount"] = task.PrivateData.SubscriptionResourceAmount
	}
	// 前端按 is_task 走任务档位渲染，缺了会把差额/退款日志当成普通动态计费。
	other["is_task"] = true
	if bc := task.PrivateData.BillingContext; bc != nil {
		other["model_price"] = bc.ModelPrice
		if bc.ModelRatio > 0 {
			other["model_ratio"] = bc.ModelRatio
		}
		other["group_ratio"] = bc.GroupRatio
		if priceData := taskBillingContextPriceData(bc); priceData != nil {
			for k, v := range priceData.OtherRatios() {
				other[k] = v
			}
		}
		if snap := bc.TieredSnapshot; snap != nil {
			other["billing_mode"] = "tiered_expr"
			other["expr_b64"] = base64.StdEncoding.EncodeToString([]byte(snap.ExprString))
			other["matched_tier"] = snap.EstimatedTier
			if len(snap.UsageFacts) > 0 {
				other["usage_facts"] = snap.UsageFacts
			}
			if count, ok := snap.UsageFacts["image_count"].(float64); ok {
				other["image_count"] = int(count)
			}
		} else if priceData := taskBillingContextPriceData(bc); priceData != nil {
			if count, ok := priceData.OtherRatios()["image_count"]; ok {
				other["image_count"] = int(count)
			}
		}
	}
	if task.TaskID != "" {
		other["task_id"] = task.TaskID
	}
	if task.PrivateData.ResultDiscarded {
		// 结果已内联交付、上游快照未落库，任何 artefact 都取不回来。
		other["result_discarded"] = true
	}
	if execution := task.PrivateData.Execution; execution != nil && execution.TaskPlugin != nil {
		plugin := execution.TaskPlugin
		pluginInfo := map[string]any{
			"key":         plugin.Key,
			"name":        plugin.Name,
			"version":     plugin.Version,
			"api_version": plugin.APIVersion,
			"generation":  plugin.Generation,
		}
		if plugin.Author != nil {
			pluginInfo["author"] = map[string]any{"name": plugin.Author.Name, "url": plugin.Author.URL}
		}
		adminInfo, _ := other["admin_info"].(map[string]any)
		if adminInfo == nil {
			adminInfo = map[string]any{}
			other["admin_info"] = adminInfo
		}
		adminInfo["task_plugin"] = pluginInfo
	}
	if task.PrivateData.UpstreamTaskID != "" || task.PrivateData.NodeName != "" {
		rootInfo, _ := other["root_info"].(map[string]any)
		if rootInfo == nil {
			rootInfo = map[string]any{}
			other["root_info"] = rootInfo
		}
		if task.PrivateData.UpstreamTaskID != "" {
			rootInfo["upstream_task_id"] = task.PrivateData.UpstreamTaskID
		}
		if task.PrivateData.NodeName != "" {
			rootInfo["node_name"] = task.PrivateData.NodeName
		}
		// root 视图只保留运行期标识，作者等元数据留在 admin 视图。
		if execution := task.PrivateData.Execution; execution != nil && execution.TaskPlugin != nil {
			plugin := execution.TaskPlugin
			rootInfo["task_plugin"] = map[string]any{
				"key":         plugin.Key,
				"name":        plugin.Name,
				"version":     plugin.Version,
				"api_version": plugin.APIVersion,
				"generation":  plugin.Generation,
			}
		}
	}
	props := task.Properties
	if props.UpstreamModelName != "" && props.UpstreamModelName != props.OriginModelName {
		other["is_model_mapped"] = true
		other["upstream_model_name"] = props.UpstreamModelName
	}
	return other
}

func taskBillingContextPriceData(bc *model.TaskBillingContext) *types.PriceData {
	if bc == nil || len(bc.OtherRatios) == 0 {
		return nil
	}
	priceData := &types.PriceData{}
	if !priceData.ReplaceOtherRatios(bc.OtherRatios) {
		return nil
	}
	return priceData
}

// taskModelName 从 BillingContext 或 Properties 中获取模型名称。
func taskModelName(task *model.Task) string {
	if task == nil {
		return ""
	}
	if bc := task.PrivateData.BillingContext; bc != nil && bc.OriginModelName != "" {
		return bc.OriginModelName
	}
	return task.Properties.OriginModelName
}

// taskBillingSnapshotRatios returns the pricing ratios captured when an
// asynchronous task was submitted through a subscription. A task paid from
// the wallet intentionally returns no snapshot so its token reconciliation
// keeps using the current live settings. The two ratios are independent:
// older tasks may have a group snapshot without a model snapshot (or vice
// versa), and each valid value should still be honored.
func taskBillingSnapshotRatios(task *model.Task) (modelRatio float64, hasModelRatio bool, groupRatio float64, hasGroupRatio bool) {
	if task == nil || !taskIsSubscription(task) {
		return 0, false, 0, false
	}
	billingContext := task.PrivateData.BillingContext
	if billingContext == nil || !billingContext.FixedGroupRatio {
		return 0, false, 0, false
	}
	if billingContext.ModelRatio > 0 && !math.IsNaN(billingContext.ModelRatio) && !math.IsInf(billingContext.ModelRatio, 0) {
		modelRatio, hasModelRatio = billingContext.ModelRatio, true
	}
	if billingContext.GroupRatio > 0 && billingContext.GroupRatio <= model.SubscriptionMaxBillingRatio && !math.IsNaN(billingContext.GroupRatio) && !math.IsInf(billingContext.GroupRatio, 0) {
		groupRatio, hasGroupRatio = billingContext.GroupRatio, true
	}
	return modelRatio, hasModelRatio, groupRatio, hasGroupRatio
}

// RefundTaskQuota 统一的任务失败退款逻辑。
// 当异步任务失败时，退还资金与令牌额度，并回减用户和渠道用量。
// 返回资金来源是否已成功退还；失败时保留 quota，供显式重试或人工对账。
func RefundTaskQuota(ctx context.Context, task *model.Task, reason string) bool {
	quota := task.Quota
	if quota == 0 {
		return true
	}

	// 1. 退还资金来源（钱包或订阅）
	if err := taskRefundFunding(task, quota); err != nil {
		logger.LogWarn(ctx, fmt.Sprintf("退还资金来源失败 task %s: %s", task.TaskID, err.Error()))
		return false
	}

	// 2. 退还令牌额度
	taskAdjustTokenQuota(ctx, task, -quota)

	// 3. 回减预扣时累计的用户和渠道用量，请求次数保持不变
	model.UpdateUserUsedQuota(task.UserId, -quota)
	if task.ChannelId > 0 {
		model.UpdateChannelUsedQuota(task.ChannelId, -quota)
	}

	// 4. 记录日志
	other := taskBillingOther(task)
	other["task_id"] = task.TaskID
	other["reason"] = reason
	model.RecordTaskBillingLog(model.RecordTaskBillingLogParams{
		UserId:    task.UserId,
		LogType:   model.LogTypeRefund,
		Content:   LogMessagesFromText(""),
		ChannelId: task.ChannelId,
		ModelName: taskModelName(task),
		Quota:     quota,
		TokenId:   task.PrivateData.TokenId,
		Group:     task.Group,
		Other:     LogOtherFromMap(other),
	})

	// 5. 资金退款完成后再清除持久化标记。
	// 回写失败必须显式告警，避免漏掉潜在的重复退款风险。
	task.Quota = 0
	if err := task.UpdateQuota(); err != nil {
		logger.LogError(ctx, fmt.Sprintf("退款成功但清除 task quota 失败 task %s: %s", task.TaskID, err.Error()))
	}
	return true
}

// RecalculateTaskQuota 通用的异步差额结算。
// actualQuota 是任务完成后的实际应扣额度，与预扣额度 (task.Quota) 做差额结算。
// reason 用于日志记录（例如 "token重算" 或 "adaptor调整"）。
// clamps 可选：若计算 actualQuota 时发生额度饱和，将其记入日志 admin_info（仅管理员可见）。
func RecalculateTaskQuota(ctx context.Context, task *model.Task, actualQuota int, reason string, clamps ...*common.QuotaClamp) {
	// actualQuota 为 0 是合法结果（全额退款），只有负数才是坏数据。
	if task == nil || actualQuota < 0 {
		return
	}
	preConsumedQuota := task.Quota
	quotaDelta := actualQuota - preConsumedQuota

	if quotaDelta == 0 {
		logger.LogInfo(ctx, fmt.Sprintf("任务 %s 预扣费准确（%s，%s）",
			task.TaskID, logger.LogQuota(actualQuota), reason))
		return
	}

	logger.LogInfo(ctx, fmt.Sprintf("任务 %s 差额结算：delta=%s（实际：%s，预扣：%s，%s）",
		task.TaskID,
		logger.LogQuota(quotaDelta),
		logger.LogQuota(actualQuota),
		logger.LogQuota(preConsumedQuota),
		reason,
	))

	// 调整资金来源
	if err := taskAdjustFunding(task, quotaDelta); err != nil {
		logger.LogError(ctx, fmt.Sprintf("差额结算资金调整失败 task %s: %s", task.TaskID, err.Error()))
		return
	}

	// 调整令牌额度
	taskAdjustTokenQuota(ctx, task, quotaDelta)

	task.Quota = actualQuota
	if err := task.UpdateQuota(); err != nil {
		logger.LogError(ctx, fmt.Sprintf("差额结算回写 quota 失败 task %s: %s", task.TaskID, err.Error()))
	}

	// 提交阶段已经累计过一次请求；结算阶段只调整最终用量。
	model.UpdateUserUsedQuota(task.UserId, quotaDelta)
	if task.ChannelId > 0 {
		model.UpdateChannelUsedQuota(task.ChannelId, quotaDelta)
	}

	var logType int
	var logQuota int
	if quotaDelta > 0 {
		logType = model.LogTypeConsume
		logQuota = quotaDelta
	} else {
		logType = model.LogTypeRefund
		logQuota = -quotaDelta
	}
	other := taskBillingOther(task)
	other["task_id"] = task.TaskID
	other["pre_consumed_quota"] = preConsumedQuota
	other["actual_quota"] = actualQuota
	for _, clamp := range clamps {
		attachQuotaSaturationToOther(other, clamp)
	}
	model.RecordTaskBillingLog(model.RecordTaskBillingLogParams{
		UserId:    task.UserId,
		LogType:   logType,
		Content:   LogMessagesFromText(reason),
		ChannelId: task.ChannelId,
		ModelName: taskModelName(task),
		Quota:     logQuota,
		TokenId:   task.PrivateData.TokenId,
		Group:     task.Group,
		Other:     LogOtherFromMap(other),
		NodeName:  task.PrivateData.NodeName,
	})
}

// RecalculateTaskQuotaByTokens 根据实际 token 消耗重新计费（异步差额结算）。
// 当任务成功且返回了 totalTokens 时，根据模型倍率和分组倍率重新计算实际扣费额度，
// 与预扣费的差额进行补扣或退还。支持钱包和订阅计费来源。
func RecalculateTaskQuotaByTokens(ctx context.Context, task *model.Task, totalTokens int) bool {
	if task == nil || totalTokens <= 0 {
		return false
	}

	modelName := taskModelName(task)

	// Newly submitted subscription tasks carry both ratios in their billing
	// context.  Use those snapshots so changing a live model/group setting
	// while the upstream task is running cannot change the purchased package's
	// eventual charge.  Wallet tasks (and legacy tasks without a snapshot)
	// continue to use the live settings.
	modelRatio, hasModelSnapshot, groupRatio, hasGroupSnapshot := taskBillingSnapshotRatios(task)
	hasRatioSetting := hasModelSnapshot
	if !hasModelSnapshot {
		modelRatio, hasRatioSetting, _ = ratio_setting.GetModelRatio(modelName)
	}
	// 只有配置了倍率(非固定价格)时才按 token 重新计费
	if !hasRatioSetting || modelRatio <= 0 {
		return false
	}

	finalGroupRatio := groupRatio
	if !hasGroupSnapshot {
		// Live wallet pricing needs the task's group. A subscription task with
		// a persisted group snapshot does not: the package ratio is complete
		// on its own and should remain usable even if the user/group record is
		// unavailable during a later poll.
		group := task.Group
		if group == "" {
			user, err := model.GetUserById(task.UserId, false)
			if err == nil {
				group = user.Group
			}
		}
		if group == "" {
			return false
		}
		liveGroupRatio := ratio_setting.GetGroupRatio(group)
		userGroupRatio, hasUserGroupRatio := ratio_setting.GetGroupGroupRatio(group, group)
		if hasUserGroupRatio {
			finalGroupRatio = userGroupRatio
		} else {
			finalGroupRatio = liveGroupRatio
		}
	}

	// 计算 OtherRatios 乘积（视频折扣、时长等）
	otherMultiplier := 1.0
	if priceData := taskBillingContextPriceData(task.PrivateData.BillingContext); priceData != nil {
		otherMultiplier = priceData.OtherRatioMultiplier()
	}

	// 计算实际应扣费额度: totalTokens * modelRatio * groupRatio * otherMultiplier（饱和转换，防止溢出成负数）
	actualQuota, clamp := common.QuotaFromFloatChecked(float64(totalTokens) * modelRatio * finalGroupRatio * otherMultiplier)

	reason := fmt.Sprintf("token重算：tokens=%d, modelRatio=%.2f, groupRatio=%.2f, otherMultiplier=%.4f", totalTokens, modelRatio, finalGroupRatio, otherMultiplier)
	RecalculateTaskQuota(ctx, task, actualQuota, reason, clamp)
	return true
}

// EvaluateTaskCompletionUsage re-prices a task with the usage the adaptor
// reported after completion, on top of the facts captured at submit time.
func EvaluateTaskCompletionUsage(snap *billingexpr.BillingSnapshot, facts map[string]any) (billingexpr.TieredResult, map[string]any, error) {
	if snap == nil {
		return billingexpr.TieredResult{}, nil, fmt.Errorf("task billing snapshot is missing")
	}
	usage := make(map[string]any, len(snap.UsageFacts)+len(facts))
	maps.Copy(usage, snap.UsageFacts)
	maps.Copy(usage, facts)
	result, err := billingexpr.ComputeTieredQuotaWithRequest(snap, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: usage})
	if err == nil && (result.ActualQuotaBeforeGroup < 0 || math.IsNaN(result.ActualQuotaBeforeGroup)) {
		err = fmt.Errorf("task completion expression produced an invalid cost")
	}
	return result, usage, err
}

// taskDeliveredInline reports whether the submitting HTTP request itself
// returns the deliverable, so the usage log presents it as synchronous.
func taskDeliveredInline(c *gin.Context, task *model.Task) bool {
	if task != nil && (task.Status == model.TaskStatusSuccess || task.Status == model.TaskStatusFailure) {
		return true
	}
	pinnedValue, exists := c.Get(jsplugin.ContextKeyPinnedEndpoint)
	if !exists {
		return false
	}
	pinned, ok := pinnedValue.(jsplugin.PinnedEndpoint)
	return ok && pinned.Protocol == jsplugin.ProtocolOpenAIImage
}
