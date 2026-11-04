package dto

type (
	BillingEstimateIn struct {
		OriginAddress        string  // 出发地
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationAddress   string  // 目的地
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
	}
	BillingEstimateOut struct {
		EstimateMileage  float64                  // 预估里程；单位：公里
		EstimateDuration float64                  // 预估时长；单位：分钟
		EstimateDetails  []*BillingEstimateDetail // 预估明细
		EstimateAmount   string                   // 预估金额；单位：元
	}
	BillingEstimateDetail struct {
		FeeCode     string // 费用编码
		FeeName     string // 费用名称
		FeeDescribe string // 费用描述
		FeeAmount   string // 费用金额；单位：元
	}
)

type (
	BillingRuleDetailIn struct {
		BillingRuleID string // 计费规则编号
		BillingTime   string // 计费时间
	}
	BillingRuleDetailOut struct {
		StartTime                                 string  // 开始时间
		EndTime                                   string  // 结束时间
		StartingPriceInsideRegion                 float64 // 区域内起步价；单位：元
		StartingPriceInsideRegionIncludeMileage   float64 // 区域内起步价包含里程；单位：公里
		StartingPriceInsideRegionIncludeDuration  float64 // 区域内起步价包含时长；单位：分钟
		StartingPriceOutsideRegion                float64 // 区域外起步价；单位：元
		StartingPriceOutsideRegionIncludeMileage  float64 // 区域外起步价包含里程；单位：公里
		StartingPriceOutsideRegionIncludeDuration float64 // 区域外起步价包含时长；单位：分钟
		MileagePrice                              float64 // 里程费；单位：元/公里
		DurationPrice                             float64 // 时长费；单位：元/分钟
		FreeWaitingDuration                       float64 // 免费等候时长；单位：分钟
		WaitingPrice                              float64 // 等候费；单位：元/分钟
		DirectionPolicy                           string  // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	}
)

type (
	BillingRuleInfoIn struct {
		BillingRuleID string // 计费规则编号
	}
	BillingRuleInfoOut struct {
		RegionID           string               // 区域编号
		BillingRuleName    string               // 计费规则名称
		BillingRuleDetails []*BillingRuleDetail // 计费规则明细
		DirectionPolicy    string               // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		IsDefault          bool                 // 是否默认
		Status             bool                 // 状态；true=启用，false=禁用
		Version            int                  // 乐观锁版本号
	}
	BillingRuleDetail struct {
		StartTime                                 string  // 开始时间
		EndTime                                   string  // 结束时间
		StartingPriceInsideRegion                 float64 // 区域内起步价；单位：元
		StartingPriceInsideRegionIncludeMileage   float64 // 区域内起步价包含里程；单位：公里
		StartingPriceInsideRegionIncludeDuration  float64 // 区域内起步价包含时长；单位：分钟
		StartingPriceOutsideRegion                float64 // 区域外起步价；单位：元
		StartingPriceOutsideRegionIncludeMileage  float64 // 区域外起步价包含里程；单位：公里
		StartingPriceOutsideRegionIncludeDuration float64 // 区域外起步价包含时长；单位：分钟
		MileagePrice                              float64 // 里程费；单位：元/公里
		DurationPrice                             float64 // 时长费；单位：元/分钟
		FreeWaitingDuration                       float64 // 免费等候时长；单位：分钟
		WaitingPrice                              float64 // 等候费；单位：元/分钟
	}
)
