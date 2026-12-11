package controller

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ---- Shared types ----

type SubscriptionPlanDTO struct {
	Plan model.SubscriptionPlan `json:"plan"`
}

type BillingPreferenceRequest struct {
	BillingPreference string `json:"billing_preference"`
}

type SubscriptionBalancePayRequest struct {
	PlanId int `json:"plan_id"`
}

// ---- User APIs ----

func GetSubscriptionPlans(c *gin.Context) {
	if !operation_setting.IsPaymentComplianceConfirmed() {
		common.ApiSuccess(c, []SubscriptionPlanDTO{})
		return
	}

	var plans []model.SubscriptionPlan
	if err := model.DB.Where("enabled = ?", true).Order("sort_order desc, id desc").Find(&plans).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	result := make([]SubscriptionPlanDTO, 0, len(plans))
	for _, p := range plans {
		p.NormalizeDefaults()
		result = append(result, SubscriptionPlanDTO{
			Plan: p,
		})
	}
	common.ApiSuccess(c, result)
}

func GetSubscriptionSelf(c *gin.Context) {
	userId := c.GetInt("id")
	settingMap, _ := model.GetUserSetting(userId, false)
	pref := common.NormalizeBillingPreference(settingMap.BillingPreference)

	// Get all subscriptions (including expired)
	allSubscriptions, err := model.GetAllUserSubscriptions(userId)
	if err != nil {
		allSubscriptions = []model.SubscriptionSummary{}
	}

	// Get active subscriptions for backward compatibility
	activeSubscriptions, err := model.GetAllActiveUserSubscriptions(userId)
	if err != nil {
		activeSubscriptions = []model.SubscriptionSummary{}
	}

	common.ApiSuccess(c, gin.H{
		"billing_preference": pref,
		// 未设置时按允许处理，与升级前的行为一致。
		"allow_wallet_overflow_after_quota": settingMap.AllowWalletOverflowAfterQuota == nil || *settingMap.AllowWalletOverflowAfterQuota,
		"subscriptions":                     activeSubscriptions, // all active subscriptions
		"all_subscriptions":                 allSubscriptions,    // all subscriptions including expired
	})
}

func UpdateSubscriptionPreference(c *gin.Context) {
	userId := c.GetInt("id")
	var req BillingPreferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	pref := common.NormalizeBillingPreference(req.BillingPreference)

	user, err := model.GetUserById(userId, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	current := user.GetSetting()
	current.BillingPreference = pref
	if err := model.UpdateUserSetting(user.Id, current); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"billing_preference": pref})
}

type WalletOverflowAfterQuotaRequest struct {
	Allow *bool `json:"allow"`
}

// UpdateWalletOverflowAfterQuota 允许用户自己决定套餐额度用完后是否继续用余额。
// 套餐自身的 allow_wallet_overflow=false 仍然是硬性禁止，这里只收窄用户的可用范围。
func UpdateWalletOverflowAfterQuota(c *gin.Context) {
	userId := c.GetInt("id")
	var req WalletOverflowAfterQuotaRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Allow == nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	user, err := model.GetUserById(userId, true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	current := user.GetSetting()
	current.AllowWalletOverflowAfterQuota = req.Allow
	if err := model.UpdateUserSetting(user.Id, current); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"allow_wallet_overflow_after_quota": *req.Allow})
}

func SubscriptionRequestBalancePay(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}
	if !requireTopUpEnabled(c) {
		return
	}

	userId := c.GetInt("id")
	var req SubscriptionBalancePayRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.PlanId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}

	if err := model.PurchaseSubscriptionWithBalance(userId, req.PlanId); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

// ---- Admin APIs ----

func AdminListSubscriptionPlans(c *gin.Context) {
	var plans []model.SubscriptionPlan
	if err := model.DB.Order("sort_order desc, id desc").Find(&plans).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	result := make([]SubscriptionPlanDTO, 0, len(plans))
	for _, p := range plans {
		p.NormalizeDefaults()
		result = append(result, SubscriptionPlanDTO{
			Plan: p,
		})
	}
	common.ApiSuccess(c, result)
}

type AdminUpsertSubscriptionPlanRequest struct {
	Plan model.SubscriptionPlan `json:"plan"`
}

func validateSubscriptionApplicableGroups(groups, legacyGroups []string) error {
	if len(groups) > 64 {
		return errors.New("适用分组数量不能超过64个")
	}
	available := ratio_setting.GetGroupRatioCopy()
	legacy := make(map[string]struct{}, len(legacyGroups))
	for _, group := range legacyGroups {
		legacy[strings.TrimSpace(group)] = struct{}{}
	}
	for _, group := range groups {
		group = strings.TrimSpace(group)
		if group == "" {
			continue
		}
		if len(group) > 64 {
			return errors.New("分组名称长度不能超过64个字符")
		}
		if _, ok := available[group]; ok {
			continue
		}
		if _, ok := legacy[group]; ok {
			continue
		}
		return fmt.Errorf("适用分组不存在: %s", group)
	}
	return nil
}

func validateSubscriptionPlanPresentation(plan model.SubscriptionPlan) error {
	if plan.BillingRatio < 0 || plan.BillingRatio > model.SubscriptionMaxBillingRatio || math.IsNaN(plan.BillingRatio) || math.IsInf(plan.BillingRatio, 0) {
		return fmt.Errorf("套餐固定扣费倍率必须是0到%d之间的有限数字", model.SubscriptionMaxBillingRatio)
	}
	if plan.EffectiveBillingRatio() <= 0 {
		return errors.New("该模型系列没有默认扣费倍率，请填写大于0的套餐固定扣费倍率")
	}
	if len(strings.TrimSpace(plan.BadgeText)) > 64 {
		return errors.New("卡片标签不能超过64个字符")
	}
	if len(plan.Benefits) > 12 {
		return errors.New("套餐权益最多配置12条")
	}
	for _, benefit := range plan.Benefits {
		if len(strings.TrimSpace(benefit)) > 240 {
			return errors.New("单条套餐权益不能超过240个字符")
		}
	}
	if len(plan.BonusResources) > model.SubscriptionMaxBonusResources {
		return fmt.Errorf("赠送资源最多配置%d项", model.SubscriptionMaxBonusResources)
	}
	seen := make(map[string]struct{}, len(plan.BonusResources))
	for _, resource := range plan.BonusResources {
		key := strings.TrimSpace(strings.ToLower(resource.ResourceKey))
		resourceType := strings.TrimSpace(strings.ToLower(resource.ResourceType))
		modelName := strings.TrimSpace(resource.ModelName)
		if key == "" {
			key = strings.ToLower(modelName)
		}
		if key == "" || modelName == "" {
			return errors.New("赠送资源必须填写资源键和模型名称")
		}
		if resourceType == "" {
			resourceType = model.SubscriptionResourceTypeQuota
		}
		if resourceType != model.SubscriptionResourceTypeQuota && resourceType != model.SubscriptionResourceTypeImageCount {
			return errors.New("赠送资源类型无效")
		}
		if resource.Amount <= 0 || resource.Amount > int64(common.MaxQuota) {
			return fmt.Errorf("赠送资源数量必须在1到%d之间", common.MaxQuota)
		}
		if len(key) > 128 || len(modelName) > 128 || len(strings.TrimSpace(resource.DisplayName)) > 128 {
			return errors.New("赠送资源名称不能超过128个字符")
		}
		dedupeKey := key + "\x00" + resourceType
		if _, ok := seen[dedupeKey]; ok {
			return fmt.Errorf("赠送资源重复: %s", key)
		}
		seen[dedupeKey] = struct{}{}
	}
	return nil
}

func AdminCreateSubscriptionPlan(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}

	var req AdminUpsertSubscriptionPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := validateSubscriptionPlanPresentation(req.Plan); err != nil {
		common.ApiError(c, err)
		return
	}
	req.Plan.Id = 0
	req.Plan.NormalizeDefaults()
	if err := validateSubscriptionApplicableGroups(req.Plan.ApplicableGroups, nil); err != nil {
		common.ApiError(c, err)
		return
	}
	if strings.TrimSpace(req.Plan.Title) == "" {
		common.ApiErrorT(c, "Subscription plan title cannot be empty")
		return
	}
	if req.Plan.PriceAmount < 0 {
		common.ApiErrorT(c, "Price cannot be negative")
		return
	}
	if req.Plan.PriceAmount > 9999 {
		common.ApiErrorT(c, "Price cannot exceed 9999")
		return
	}
	req.Plan.Currency = model.SubscriptionCurrencyCNY
	if req.Plan.AllowBalancePay == nil {
		req.Plan.AllowBalancePay = common.GetPointer(true)
	}
	if req.Plan.AllowWalletOverflow == nil {
		req.Plan.AllowWalletOverflow = common.GetPointer(true)
	}
	if req.Plan.DurationUnit == "" {
		req.Plan.DurationUnit = model.SubscriptionDurationMonth
	}
	if req.Plan.DurationValue <= 0 && req.Plan.DurationUnit != model.SubscriptionDurationCustom {
		req.Plan.DurationValue = 1
	}
	if req.Plan.MaxPurchasePerUser < 0 {
		common.ApiErrorT(c, "Purchase limit cannot be negative")
		return
	}
	if req.Plan.TotalAmount < 0 {
		common.ApiErrorT(c, "Total quota cannot be negative")
		return
	}
	if req.Plan.DailyAmount < 0 || req.Plan.WeeklyAmount < 0 || req.Plan.MonthlyAmount < 0 {
		common.ApiErrorMsg(c, "周期额度不能为负数")
		return
	}
	req.Plan.UpgradeGroup = strings.TrimSpace(req.Plan.UpgradeGroup)
	if req.Plan.UpgradeGroup != "" {
		if _, ok := ratio_setting.GetGroupRatioCopy()[req.Plan.UpgradeGroup]; !ok {
			common.ApiErrorT(c, "Upgrade group does not exist")
			return
		}
	}
	req.Plan.DowngradeGroup = strings.TrimSpace(req.Plan.DowngradeGroup)
	if req.Plan.DowngradeGroup != "" {
		if _, ok := ratio_setting.GetGroupRatioCopy()[req.Plan.DowngradeGroup]; !ok {
			common.ApiErrorT(c, "Downgrade group does not exist")
			return
		}
	}
	req.Plan.QuotaResetPeriod = model.NormalizeResetPeriod(req.Plan.QuotaResetPeriod)
	if req.Plan.QuotaResetPeriod == model.SubscriptionResetCustom && req.Plan.QuotaResetCustomSeconds <= 0 {
		common.ApiErrorT(c, "Custom reset cycle must be greater than 0 seconds")
		return
	}
	err := model.DB.Create(&req.Plan).Error
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InvalidateSubscriptionPlanCache(req.Plan.Id)
	common.ApiSuccess(c, req.Plan)
}

func AdminUpdateSubscriptionPlan(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}

	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		common.ApiErrorT(c, "Invalid ID")
		return
	}
	var req AdminUpsertSubscriptionPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := validateSubscriptionPlanPresentation(req.Plan); err != nil {
		common.ApiError(c, err)
		return
	}
	if strings.TrimSpace(req.Plan.Title) == "" {
		common.ApiErrorT(c, "Subscription plan title cannot be empty")
		return
	}
	if req.Plan.PriceAmount < 0 {
		common.ApiErrorT(c, "Price cannot be negative")
		return
	}
	if req.Plan.PriceAmount > 9999 {
		common.ApiErrorT(c, "Price cannot exceed 9999")
		return
	}
	existingPlan, err := model.GetSubscriptionPlanById(id)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req.Plan.Id = id
	req.Plan.NormalizeDefaults()
	if err := validateSubscriptionApplicableGroups(req.Plan.ApplicableGroups, existingPlan.ApplicableGroups); err != nil {
		common.ApiError(c, err)
		return
	}
	req.Plan.Currency = model.SubscriptionCurrencyCNY
	if req.Plan.DurationUnit == "" {
		req.Plan.DurationUnit = model.SubscriptionDurationMonth
	}
	if req.Plan.DurationValue <= 0 && req.Plan.DurationUnit != model.SubscriptionDurationCustom {
		req.Plan.DurationValue = 1
	}
	if req.Plan.MaxPurchasePerUser < 0 {
		common.ApiErrorT(c, "Purchase limit cannot be negative")
		return
	}
	if req.Plan.TotalAmount < 0 {
		common.ApiErrorT(c, "Total quota cannot be negative")
		return
	}
	if req.Plan.DailyAmount < 0 || req.Plan.WeeklyAmount < 0 || req.Plan.MonthlyAmount < 0 {
		common.ApiErrorMsg(c, "周期额度不能为负数")
		return
	}
	req.Plan.UpgradeGroup = strings.TrimSpace(req.Plan.UpgradeGroup)
	if req.Plan.UpgradeGroup != "" {
		if _, ok := ratio_setting.GetGroupRatioCopy()[req.Plan.UpgradeGroup]; !ok {
			common.ApiErrorT(c, "Upgrade group does not exist")
			return
		}
	}
	req.Plan.DowngradeGroup = strings.TrimSpace(req.Plan.DowngradeGroup)
	if req.Plan.DowngradeGroup != "" {
		if _, ok := ratio_setting.GetGroupRatioCopy()[req.Plan.DowngradeGroup]; !ok {
			common.ApiErrorT(c, "Downgrade group does not exist")
			return
		}
	}
	req.Plan.QuotaResetPeriod = model.NormalizeResetPeriod(req.Plan.QuotaResetPeriod)
	if req.Plan.QuotaResetPeriod == model.SubscriptionResetCustom && req.Plan.QuotaResetCustomSeconds <= 0 {
		common.ApiErrorT(c, "Custom reset cycle must be greater than 0 seconds")
		return
	}

	applicableGroups, err := common.Marshal(req.Plan.ApplicableGroups)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	includedModels, err := common.Marshal(req.Plan.IncludedModels)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	benefits, err := common.Marshal(req.Plan.Benefits)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	bonusResources, err := common.Marshal(req.Plan.BonusResources)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	err = model.DB.Transaction(func(tx *gorm.DB) error {
		// update plan (allow zero values updates with map)
		updateMap := map[string]any{
			"title":                      req.Plan.Title,
			"subtitle":                   req.Plan.Subtitle,
			"price_amount":               req.Plan.PriceAmount,
			"currency":                   req.Plan.Currency,
			"billing_ratio":              req.Plan.BillingRatio,
			"duration_unit":              req.Plan.DurationUnit,
			"duration_value":             req.Plan.DurationValue,
			"custom_seconds":             req.Plan.CustomSeconds,
			"enabled":                    req.Plan.Enabled,
			"sale_enabled":               req.Plan.SaleEnabled,
			"sort_order":                 req.Plan.SortOrder,
			"stripe_price_id":            req.Plan.StripePriceId,
			"creem_product_id":           req.Plan.CreemProductId,
			"waffo_pancake_product_id":   req.Plan.WaffoPancakeProductId,
			"max_purchase_per_user":      req.Plan.MaxPurchasePerUser,
			"total_amount":               req.Plan.TotalAmount,
			"daily_amount":               req.Plan.DailyAmount,
			"weekly_amount":              req.Plan.WeeklyAmount,
			"monthly_amount":             req.Plan.MonthlyAmount,
			"upgrade_group":              req.Plan.UpgradeGroup,
			"downgrade_group":            req.Plan.DowngradeGroup,
			"applicable_groups":          string(applicableGroups),
			"model_family":               req.Plan.ModelFamily,
			"included_models":            string(includedModels),
			"badge_text":                 req.Plan.BadgeText,
			"is_recommended":             req.Plan.IsRecommended,
			"benefits":                   string(benefits),
			"bonus_resources":            string(bonusResources),
			"quota_reset_period":         req.Plan.QuotaResetPeriod,
			"quota_reset_custom_seconds": req.Plan.QuotaResetCustomSeconds,
			"updated_at":                 common.GetTimestamp(),
		}
		if req.Plan.AllowBalancePay != nil {
			updateMap["allow_balance_pay"] = *req.Plan.AllowBalancePay
		}
		if req.Plan.AllowWalletOverflow != nil {
			updateMap["allow_wallet_overflow"] = *req.Plan.AllowWalletOverflow
		}
		if err := tx.Model(&model.SubscriptionPlan{}).Where("id = ?", id).Updates(updateMap).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	model.InvalidateSubscriptionPlanCache(id)
	// Buyers keep the models their plan grants today, not the list frozen when
	// they checked out: carry additions into every still-active subscription.
	if added := model.SubscriptionPlanAddedModels(existingPlan.IncludedModels, req.Plan.IncludedModels); len(added) > 0 {
		extended, err := model.ExtendActiveSubscriptionsWithPlanModels(id, added)
		if err != nil {
			common.SysError("failed to extend active subscriptions with new plan models: " + err.Error())
		} else if extended > 0 {
			common.SysLog(fmt.Sprintf("plan %d: extended %d active subscription(s) with %d new model(s)", id, extended, len(added)))
		}
	}
	common.ApiSuccess(c, nil)
}

type AdminUpdateSubscriptionPlanStatusRequest struct {
	Enabled *bool `json:"enabled"`
}

func AdminUpdateSubscriptionPlanStatus(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}

	id, _ := strconv.Atoi(c.Param("id"))
	if id <= 0 {
		common.ApiErrorT(c, "Invalid ID")
		return
	}
	var req AdminUpdateSubscriptionPlanStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := model.DB.Model(&model.SubscriptionPlan{}).Where("id = ?", id).Update("enabled", *req.Enabled).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	model.InvalidateSubscriptionPlanCache(id)
	common.ApiSuccess(c, nil)
}

type AdminBindSubscriptionRequest struct {
	UserId             int   `json:"user_id"`
	PlanId             int   `json:"plan_id"`
	EffectiveStartTime int64 `json:"effective_start_time"`
	ImportUsage        bool  `json:"import_usage"`
	ClearWallet        bool  `json:"clear_wallet"`
	ConfirmOverLimit   bool  `json:"confirm_over_limit"`
}

type AdminSubscriptionUsagePreviewRequest struct {
	UserId             int   `json:"user_id"`
	PlanId             int   `json:"plan_id"`
	EffectiveStartTime int64 `json:"effective_start_time"`
}

func AdminPreviewSubscriptionUsage(c *gin.Context) {
	var req AdminSubscriptionUsagePreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.UserId <= 0 || req.PlanId <= 0 {
		common.ApiErrorMsg(c, "参数错误")
		return
	}
	preview, err := model.PreviewAdminSubscriptionUsage(req.UserId, req.PlanId, req.EffectiveStartTime)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, preview)
}

func AdminBindSubscription(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}

	var req AdminBindSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.UserId <= 0 || req.PlanId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	_, preview, msg, err := model.AdminBindSubscriptionWithOptions(req.UserId, req.PlanId, model.AdminSubscriptionBindOptions{
		EffectiveStartTime: req.EffectiveStartTime,
		ImportUsage:        req.ImportUsage,
		ClearWallet:        req.ClearWallet,
		ConfirmOverLimit:   req.ConfirmOverLimit,
	})
	if err != nil {
		if errors.Is(err, model.ErrSubscriptionImportedUsageOverLimit) && preview != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error(), "data": preview})
			return
		}
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, req.UserId, "subscription.user_bind", map[string]interface{}{
		"target_user_id": req.UserId, "plan_id": req.PlanId,
		"effective_start_time": preview.EffectiveStartTime, "import_usage": req.ImportUsage,
		"clear_wallet": req.ClearWallet, "imported_amount_used": preview.AmountUsed,
	})
	subscriptionChangeSuccessWithPreview(c, common.NewMessage(msg), preview)
}

// subscriptionChangeSuccess replies to an admin subscription change. notice
// tells the admin how the user's group changes, when it does.
func subscriptionChangeSuccess(c *gin.Context, notice *common.Message) {
	if notice == nil {
		common.ApiSuccess(c, nil)
		return
	}
	data := notice.Fields()
	data["message"] = notice.Error()
	common.ApiSuccess(c, data)
}

// subscriptionChangeSuccessWithPreview adds the usage preview the bind/create
// screens render on top of the regular subscription change response.
func subscriptionChangeSuccessWithPreview(c *gin.Context, notice *common.Message, preview any) {
	data := gin.H{"preview": preview}
	if notice != nil {
		for key, value := range notice.Fields() {
			data[key] = value
		}
		data["message"] = notice.Error()
	}
	common.ApiSuccess(c, data)
}

// ---- Admin: user subscription management ----

func AdminListUserSubscriptions(c *gin.Context) {
	userId, _ := strconv.Atoi(c.Param("id"))
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid user ID")
		return
	}
	subs, err := model.GetAllUserSubscriptions(userId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, subs)
}

type AdminCreateUserSubscriptionRequest struct {
	PlanId             int   `json:"plan_id"`
	EffectiveStartTime int64 `json:"effective_start_time"`
	ImportUsage        bool  `json:"import_usage"`
	ClearWallet        bool  `json:"clear_wallet"`
	ConfirmOverLimit   bool  `json:"confirm_over_limit"`
}

type AdminResetSubscriptionRequest struct {
	PlanId           int   `json:"plan_id"`
	AdvanceResetTime *bool `json:"advance_reset_time"`
}

type AdminUpdateUserSubscriptionGroupsRequest struct {
	ApplicableGroups []string `json:"applicable_groups"`
}

func AdminUpdateUserSubscriptionGroups(c *gin.Context) {
	subscriptionId, _ := strconv.Atoi(c.Param("id"))
	if subscriptionId <= 0 {
		common.ApiErrorMsg(c, "无效的订阅ID")
		return
	}
	var req AdminUpdateUserSubscriptionGroupsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorMsg(c, "参数错误")
		return
	}
	var subscription model.UserSubscription
	if err := model.DB.First(&subscription, subscriptionId).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	if err := validateSubscriptionApplicableGroups(req.ApplicableGroups, subscription.ApplicableGroups); err != nil {
		common.ApiError(c, err)
		return
	}
	groups := model.NormalizeSubscriptionApplicableGroups(req.ApplicableGroups)
	if err := model.AdminUpdateUserSubscriptionApplicableGroups(subscriptionId, groups); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, subscription.UserId, "subscription.user_groups_update", map[string]interface{}{
		"target_user_id": subscription.UserId, "subscription_id": subscriptionId,
		"previous_groups": subscription.ApplicableGroups, "applicable_groups": groups,
	})
	common.ApiSuccess(c, gin.H{"applicable_groups": groups})
}

func resolveAdvanceResetTime(value *bool) bool {
	if value == nil {
		return true
	}
	return *value
}

func recordSubscriptionResetUserLogs(c *gin.Context, result *model.SubscriptionResetResult, adminInfo *model.AuditAdminInfo) {
	if result == nil || result.ResetCount == 0 {
		return
	}
	const action = "subscription.user_quota_reset"
	params := map[string]any{"plan_id": result.PlanId, "plan_title": result.PlanTitle}
	operation := model.AuditOperation{Action: action, Params: params}
	content := auditContentEN(action, params)
	for _, userId := range result.AffectedUserIds {
		model.RecordLogWithAdminInfo(userId, model.LogTypeManage, content, adminInfo, &operation, c)
	}
}

// AdminCreateUserSubscription creates a new user subscription from a plan (no payment).
func AdminCreateUserSubscription(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}

	userId, _ := strconv.Atoi(c.Param("id"))
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid user ID")
		return
	}
	var req AdminCreateUserSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.PlanId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	_, preview, msg, err := model.AdminBindSubscriptionWithOptions(userId, req.PlanId, model.AdminSubscriptionBindOptions{
		EffectiveStartTime: req.EffectiveStartTime,
		ImportUsage:        req.ImportUsage,
		ClearWallet:        req.ClearWallet,
		ConfirmOverLimit:   req.ConfirmOverLimit,
	})
	if err != nil {
		if errors.Is(err, model.ErrSubscriptionImportedUsageOverLimit) && preview != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error(), "data": preview})
			return
		}
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, userId, "subscription.user_bind", map[string]interface{}{
		"target_user_id": userId, "plan_id": req.PlanId,
		"effective_start_time": preview.EffectiveStartTime, "import_usage": req.ImportUsage,
		"clear_wallet": req.ClearWallet, "imported_amount_used": preview.AmountUsed,
	})
	subscriptionChangeSuccessWithPreview(c, common.NewMessage(msg), preview)
}

func AdminResetUserSubscriptionsByPlan(c *gin.Context) {
	userId, _ := strconv.Atoi(c.Param("id"))
	if userId <= 0 {
		common.ApiErrorT(c, "Invalid user ID")
		return
	}
	var req AdminResetSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if req.PlanId <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	advanceResetTime := resolveAdvanceResetTime(req.AdvanceResetTime)
	result, err := model.AdminResetUserSubscriptionsByPlan(userId, req.PlanId, advanceResetTime)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordSubscriptionResetUserLogs(c, result, auditOperatorInfo(c))
	recordManageAuditFor(c, userId, "subscription.user_plan_reset", map[string]any{
		"target_user_id":     userId,
		"plan_id":            result.PlanId,
		"plan_title":         result.PlanTitle,
		"reset_count":        result.ResetCount,
		"user_count":         result.UserCount,
		"advance_reset_time": result.AdvanceResetTime,
	})
	common.ApiSuccess(c, result)
}

func AdminResetPlanSubscriptions(c *gin.Context) {
	planId, _ := strconv.Atoi(c.Param("id"))
	if planId <= 0 {
		common.ApiErrorT(c, "Invalid ID")
		return
	}
	var req AdminResetSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	advanceResetTime := resolveAdvanceResetTime(req.AdvanceResetTime)
	result, err := model.AdminResetPlanSubscriptions(planId, advanceResetTime)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordSubscriptionResetUserLogs(c, result, auditOperatorInfo(c))
	common.SysLog(common.LogText("admin reset subscription plan %d quota: reset_count=%d user_count=%d advance_reset_time=%t",
		result.PlanId, result.ResetCount, result.UserCount, result.AdvanceResetTime))
	recordManageAudit(c, "subscription.plan_reset", map[string]any{
		"plan_id":            result.PlanId,
		"plan_title":         result.PlanTitle,
		"reset_count":        result.ResetCount,
		"user_count":         result.UserCount,
		"advance_reset_time": result.AdvanceResetTime,
	})
	common.ApiSuccess(c, result)
}

// AdminInvalidateUserSubscription cancels a user subscription immediately.
func AdminInvalidateUserSubscription(c *gin.Context) {
	subId, _ := strconv.Atoi(c.Param("id"))
	if subId <= 0 {
		common.ApiErrorT(c, "Invalid subscription ID")
		return
	}
	msg, err := model.AdminInvalidateUserSubscription(subId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	subscriptionChangeSuccess(c, msg)
}

// AdminDeleteUserSubscription hard-deletes a user subscription.
func AdminDeleteUserSubscription(c *gin.Context) {
	subId, _ := strconv.Atoi(c.Param("id"))
	if subId <= 0 {
		common.ApiErrorT(c, "Invalid subscription ID")
		return
	}
	msg, err := model.AdminDeleteUserSubscription(subId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	subscriptionChangeSuccess(c, msg)
}
