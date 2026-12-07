package helper

import (
	"fmt"
	"math"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	hosttypes "github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

func VideoAccountPriceHelper(c *gin.Context, info *relaycommon.RelayInfo, amount float64, currency string, accountGroupRatio float64) (hosttypes.PriceData, error) {
	if amount < 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return hosttypes.PriceData{}, fmt.Errorf("invalid video account model price")
	}
	amount, err := normalizeVideoAccountPriceToUSD(amount, currency)
	if err != nil {
		return hosttypes.PriceData{}, err
	}
	if accountGroupRatio <= 0 || math.IsNaN(accountGroupRatio) || math.IsInf(accountGroupRatio, 0) {
		accountGroupRatio = 1
	}
	groupRatioInfo := HandleGroupRatio(c, info)
	effectiveGroupRatio := groupRatioInfo.GroupRatio * accountGroupRatio
	if effectiveGroupRatio < 0 || math.IsNaN(effectiveGroupRatio) || math.IsInf(effectiveGroupRatio, 0) {
		return hosttypes.PriceData{}, fmt.Errorf("invalid video account group ratio")
	}
	quota, err := common.QuotaFromFloatStrict(amount * common.QuotaPerUnit * effectiveGroupRatio)
	if err != nil {
		return hosttypes.PriceData{}, err
	}
	freeModel := !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume && (effectiveGroupRatio == 0 || amount == 0)
	priceData := hosttypes.PriceData{
		FreeModel:            freeModel,
		ModelPrice:           amount,
		UsePrice:             true,
		Quota:                quota,
		GroupRatioInfo:       groupRatioInfo,
		BaseQuotaBeforeGroup: amount * common.QuotaPerUnit * accountGroupRatio,
	}
	if freeModel && priceData.BaseQuotaBeforeGroup > 0 {
		if _, ok, _ := model.GetActiveSubscriptionBillingRatio(info.UserId, info.OriginModelName, info.UsingGroup); ok {
			priceData.FreeModel = false
		}
	}
	return priceData, nil
}

func normalizeVideoAccountPriceToUSD(amount float64, currency string) (float64, error) {
	switch strings.ToUpper(strings.TrimSpace(currency)) {
	case "", "CNY", "RMB", "CN¥", "¥":
		rate := operation_setting.USDExchangeRate
		if rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
			return 0, fmt.Errorf("invalid USD/CNY exchange rate")
		}
		return amount / rate, nil
	case "USD", "$", "US$":
		return amount, nil
	default:
		return 0, fmt.Errorf("unsupported video account pricing currency: %s", currency)
	}
}
