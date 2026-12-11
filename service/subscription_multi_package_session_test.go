package service

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A package at its weekly cap must not push the request onto the wallet while
// another active package still has room.
func TestBillingSessionSkipsTheExhaustedPackage(t *testing.T) {
	truncate(t)
	now := time.Now().Unix()
	const userID = 9915
	seedUser(t, userID, 100_000)

	groups := []string{"plus/team", "pro号池"}
	modelList := []string{"gpt-6-astra", "gpt-6-sol"}

	plan := &model.SubscriptionPlan{
		Id: 9920, Title: "GPT 入门版", DurationUnit: model.SubscriptionDurationMonth, DurationValue: 1,
		TotalAmount: 150_000_000, DailyAmount: 15_000_000, WeeklyAmount: 52_500_000, MonthlyAmount: 150_000_000,
		BillingRatio: 1, Enabled: true, ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
	}
	require.NoError(t, model.DB.Create(plan).Error)

	require.NoError(t, model.DB.Create(&model.UserSubscription{
		Id: 9955, UserId: userID, PlanId: plan.Id,
		AmountTotal: 150_000_000, AmountUsed: 104_717_358, NextResetTime: now + 20*86400,
		DailyAmount: 15_000_000, DailyUsed: 2_467_203, DailyResetTime: now + 12*3600,
		WeeklyAmount: 52_500_000, WeeklyUsed: 52_268_719, WeeklyResetTime: now + 2*86400,
		MonthlyAmount: 150_000_000, MonthlyUsed: 104_717_358, MonthlyResetTime: now + 20*86400,
		StartTime: now - 12*86400, EndTime: now + 18*86400, Status: "active",
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
		AllowWalletOverflow: true, BillingRatio: 1,
	}).Error)

	require.NoError(t, model.DB.Create(&model.UserSubscription{
		Id: 9958, UserId: userID, PlanId: plan.Id,
		AmountTotal: 150_000_000, NextResetTime: now + 29*86400,
		DailyAmount: 15_000_000, DailyResetTime: now + 23*3600,
		WeeklyAmount: 52_500_000, WeeklyResetTime: now + 6*86400,
		MonthlyAmount: 150_000_000, MonthlyResetTime: now + 29*86400,
		StartTime: now - 3600, EndTime: now + 29*86400, Status: "active",
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
		AllowWalletOverflow: true, BillingRatio: 1,
	}).Error)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	info := &relaycommon.RelayInfo{
		RequestId:       "repro-weekly-cap",
		UserId:          userID,
		OriginModelName: "gpt-6-astra",
		UsingGroup:      "pro号池",
		IsPlayground:    true,
		UserSetting:     dto.UserSetting{},
		PriceData: types.PriceData{
			GroupRatioInfo:       types.GroupRatioInfo{GroupRatio: 0.2},
			BaseQuotaBeforeGroup: 500_000,
		},
	}

	session, apiErr := NewBillingSession(ctx, info, 500_000)
	require.Nil(t, apiErr)
	require.NotNil(t, session)
	t.Logf("资金来源=%s 订阅=%d 预扣=%d", session.funding.Source(), info.SubscriptionId, session.GetPreConsumedQuota())
	assert.Equal(t, BillingSourceSubscription, session.funding.Source(), "不应落到钱包")
	assert.Equal(t, 9958, info.SubscriptionId, "应使用未使用的新套餐")
}

// 套餐允许回退，但用户自己在用量页面关掉了「继续使用余额」时，不应落到钱包。
func TestBillingSessionRespectsUserWalletOverflowSwitchOff(t *testing.T) {
	truncate(t)
	now := time.Now().Unix()
	const userID = 9916
	seedUser(t, userID, 100_000)

	groups := []string{"plus/team"}
	modelList := []string{"gpt-6-astra"}
	plan := &model.SubscriptionPlan{
		Id: 9921, Title: "GPT 入门版", DurationUnit: model.SubscriptionDurationMonth, DurationValue: 1,
		TotalAmount: 150_000_000, DailyAmount: 15_000_000, WeeklyAmount: 52_500_000, MonthlyAmount: 150_000_000,
		BillingRatio: 1, Enabled: true, ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
	}
	require.NoError(t, model.DB.Create(plan).Error)
	require.NoError(t, model.DB.Create(&model.UserSubscription{
		Id: 9959, UserId: userID, PlanId: plan.Id,
		AmountTotal: 1_000, AmountUsed: 1_000, NextResetTime: now + 20*86400,
		DailyAmount: 1_000, DailyUsed: 1_000, DailyResetTime: now + 12*3600,
		WeeklyAmount: 1_000, WeeklyUsed: 1_000, WeeklyResetTime: now + 2*86400,
		MonthlyAmount: 1_000, MonthlyUsed: 1_000, MonthlyResetTime: now + 20*86400,
		StartTime: now - 86400, EndTime: now + 18*86400, Status: "active",
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
		AllowWalletOverflow: true, BillingRatio: 1,
	}).Error)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	disabled := false
	info := &relaycommon.RelayInfo{
		RequestId:       "user-overflow-off",
		UserId:          userID,
		OriginModelName: "gpt-6-astra",
		UsingGroup:      "plus/team",
		IsPlayground:    true,
		UserSetting:     dto.UserSetting{AllowWalletOverflowAfterQuota: &disabled},
		PriceData: types.PriceData{
			GroupRatioInfo:       types.GroupRatioInfo{GroupRatio: 1},
			BaseQuotaBeforeGroup: 500_000,
		},
	}

	session, apiErr := NewBillingSession(ctx, info, 500_000)
	assert.Nil(t, session, "用户关闭后不应建立钱包会话")
	require.NotNil(t, apiErr)
}

// 整包额度用尽时必须落到钱包，而不是把 "used exceeds total" 当成普通更新错误。
func TestBillingSessionFallsBackToWalletWhenTotalQuotaExhausted(t *testing.T) {
	truncate(t)
	now := time.Now().Unix()
	const userID = 9917
	seedUser(t, userID, 5_000_000)

	groups := []string{"plus/team"}
	modelList := []string{"gpt-6-astra"}
	plan := &model.SubscriptionPlan{
		Id: 9922, Title: "GPT 入门版", DurationUnit: model.SubscriptionDurationMonth, DurationValue: 1,
		TotalAmount: 150_000_000, BillingRatio: 1, Enabled: true,
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
	}
	require.NoError(t, model.DB.Create(plan).Error)
	require.NoError(t, model.DB.Create(&model.UserSubscription{
		Id: 9960, UserId: userID, PlanId: plan.Id,
		AmountTotal: 150_000_000, AmountUsed: 149_995_869,
		StartTime: now - 86400, EndTime: now + 18*86400, Status: "active",
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
		AllowWalletOverflow: true, BillingRatio: 1,
	}).Error)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	info := &relaycommon.RelayInfo{
		RequestId:       "total-quota-exhausted",
		UserId:          userID,
		OriginModelName: "gpt-6-astra",
		UsingGroup:      "plus/team",
		IsPlayground:    true,
		UserSetting:     dto.UserSetting{},
		PriceData: types.PriceData{
			GroupRatioInfo:       types.GroupRatioInfo{GroupRatio: 1},
			BaseQuotaBeforeGroup: 500_000,
		},
	}

	session, apiErr := NewBillingSession(ctx, info, 500_000)
	require.Nil(t, apiErr, "整包额度用尽时应回退钱包，不应报错")
	require.NotNil(t, session)
	assert.Equal(t, BillingSourceWallet, session.funding.Source())
}

// 日额度到顶（但整包还有余量）同样要回退钱包。
func TestBillingSessionFallsBackToWalletWhenDailyQuotaExhausted(t *testing.T) {
	truncate(t)
	now := time.Now().Unix()
	const userID = 9918
	seedUser(t, userID, 5_000_000)

	groups := []string{"plus/team"}
	modelList := []string{"gpt-6-astra"}
	plan := &model.SubscriptionPlan{
		Id: 9923, Title: "GPT 入门版", DurationUnit: model.SubscriptionDurationMonth, DurationValue: 1,
		TotalAmount: 150_000_000, DailyAmount: 15_000_000, BillingRatio: 1, Enabled: true,
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
	}
	require.NoError(t, model.DB.Create(plan).Error)
	require.NoError(t, model.DB.Create(&model.UserSubscription{
		Id: 9961, UserId: userID, PlanId: plan.Id,
		AmountTotal: 150_000_000, AmountUsed: 20_000_000,
		DailyAmount: 15_000_000, DailyUsed: 14_999_000, DailyResetTime: now + 12*3600,
		StartTime: now - 86400, EndTime: now + 18*86400, Status: "active",
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
		AllowWalletOverflow: true, BillingRatio: 1,
	}).Error)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	info := &relaycommon.RelayInfo{
		RequestId:       "daily-quota-exhausted",
		UserId:          userID,
		OriginModelName: "gpt-6-astra",
		UsingGroup:      "plus/team",
		IsPlayground:    true,
		UserSetting:     dto.UserSetting{},
		PriceData: types.PriceData{
			GroupRatioInfo:       types.GroupRatioInfo{GroupRatio: 1},
			BaseQuotaBeforeGroup: 500_000,
		},
	}

	session, apiErr := NewBillingSession(ctx, info, 500_000)
	require.Nil(t, apiErr, "日额度到顶时应回退钱包，不应报错")
	require.NotNil(t, session)
	assert.Equal(t, BillingSourceWallet, session.funding.Source())
}

// 阶梯计费的预扣估不准：预扣只扣了极小额度，结算时实际用量超出套餐剩余。
// 若不补扣，用户白用；正确行为是把差额从钱包扣。
func TestBillingSessionChargesWalletWhenSubscriptionSettleShort(t *testing.T) {
	truncate(t)
	now := time.Now().Unix()
	const userID = 9919
	seedUser(t, userID, 5_000_000)

	groups := []string{"plus/team"}
	modelList := []string{"gpt-6-astra"}
	plan := &model.SubscriptionPlan{
		Id: 9924, Title: "GPT 入门版", DurationUnit: model.SubscriptionDurationMonth, DurationValue: 1,
		TotalAmount: 1_000, BillingRatio: 1, Enabled: true,
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
	}
	require.NoError(t, model.DB.Create(plan).Error)
	require.NoError(t, model.DB.Create(&model.UserSubscription{
		Id: 9962, UserId: userID, PlanId: plan.Id,
		AmountTotal: 1_000, AmountUsed: 990,
		StartTime: now - 86400, EndTime: now + 18*86400, Status: "active",
		ApplicableGroups: groups, ModelFamily: "gpt", IncludedModels: modelList,
		AllowWalletOverflow: true, BillingRatio: 1,
	}).Error)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	info := &relaycommon.RelayInfo{
		RequestId:       "settle-short-to-wallet",
		UserId:          userID,
		OriginModelName: "gpt-6-astra",
		UsingGroup:      "plus/team",
		IsPlayground:    true,
		UserSetting:     dto.UserSetting{},
		PriceData: types.PriceData{
			GroupRatioInfo:       types.GroupRatioInfo{GroupRatio: 1},
			BaseQuotaBeforeGroup: 10,
		},
	}

	session, apiErr := NewBillingSession(ctx, info, 10)
	require.Nil(t, apiErr)
	require.NotNil(t, session)
	require.Equal(t, BillingSourceSubscription, session.funding.Source())

	quotaBefore, err := model.GetUserQuota(userID, false)
	require.NoError(t, err)

	// 实际用量 5000，远超套餐剩余 10 —— 结算应把差额记到钱包。
	settleErr := session.Settle(5_000)
	require.NoError(t, settleErr, "结算差额应转由钱包承担，不应返回错误")

	quotaAfter, err := model.GetUserQuota(userID, false)
	require.NoError(t, err)
	assert.Less(t, quotaAfter, quotaBefore, "钱包余额应被扣减")
}
