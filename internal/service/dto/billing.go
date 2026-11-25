package dto

type (
	BillingRuleDetailsIn struct {
		RuleID string // 规则编号
		Time   string // 时间
	}
	BillingRuleDetailsOut struct {
		RuleItem        *BillingRuleItem   // 规则项
		RuleDetails     []*BillingRuleItem // 规则明细
		DirectionPolicy string             // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	}
	BillingRuleItem struct {
		StartTime                      string  // 开始时间
		EndTime                        string  // 结束时间
		StartingPriceInRegion          float64 // 区域内起步价；单位：元
		StartingPriceInRegionMileage   float64 // 区域内起步价包含里程；单位：公里
		StartingPriceInRegionDuration  int     // 区域内起步价包含时长；单位：分钟
		StartingPriceOutRegion         float64 // 区域外起步价；单位：元
		StartingPriceOutRegionMileage  float64 // 区域外起步价包含里程；单位：公里
		StartingPriceOutRegionDuration int     // 区域外起步价包含时长；单位：分钟
		MileagePrice                   float64 // 里程费；单位：元/公里
		DurationPrice                  float64 // 时长费；单位：元/分钟
		FreeWaitingDuration            int     // 免费等候时长；单位：分钟
		WaitingPrice                   float64 // 等候费；单位：元/分钟
	}
)

type (
	BillingRuleInfoIn struct {
		RuleID string // 规则编号
	}
	BillingRuleInfoOut struct {
		RegionID        string             // 区域编号
		RuleName        string             // 规则名称
		RuleDetails     []*BillingRuleItem // 规则明细
		DirectionPolicy string             // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		IsDefault       bool               // 是否默认
		Status          bool               // 状态；true=启用，false=禁用
		Version         int                // 乐观锁版本号
	}
)

type (
	BillingRuleItemIn struct {
		RuleDetails any    // 规则明细
		Time        string // 时间
	}
	BillingRuleItemOut struct {
		RuleItem *BillingRuleItem // 规则项
	}
)
