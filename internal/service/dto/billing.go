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
		EstimateMileage              float64                  // 预估里程；单位：公里
		EstimateMileageInsideRegion  float64                  // 预估区域内里程；单位：公里
		EstimateMileageOutsideRegion float64                  // 预估区域外里程；单位：公里
		EstimateDuration             int                      // 预估时长；单位：分钟
		EstimateDetails              []*BillingEstimateDetail // 预估明细
		EstimateAmount               string                   // 预估金额；单位：元
	}
	BillingEstimateDetail struct {
		FeeCode     string // 费用编码
		FeeName     string // 费用名称
		FeeDescribe string // 费用描述
		FeeAmount   string // 费用金额；单位：元
	}
)

type (
	BillingRuleAddIn struct {
		RegionID           string               // 区域编号
		BillingRuleName    string               // 计费规则名称
		BillingRuleDetails []*BillingRuleDetail // 计费规则明细
		IsDefault          bool                 // 是否默认
		Status             bool                 // 状态；true=启用，false=禁用
	}
	BillingRuleAddOut struct {
		BillingRuleID string // 计费规则编号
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
		IsDefault          bool                 // 是否默认
		Status             bool                 // 状态；true=启用，false=禁用
		Version            int                  // 乐观锁版本号
	}
	BillingRuleDetail struct {
		StartTime                                 string  // 开始时间
		EndTime                                   string  // 结束时间
		StartingPriceInsideRegion                 float64 // 区域内起步价；单位：元
		StartingPriceInsideRegionIncludeMileage   float64 // 区域内起步价包含里程；单位：公里
		StartingPriceInsideRegionIncludeDuration  int     // 区域内起步价包含时长；单位：分钟
		MileagePriceInsideRegion                  float64 // 区域内里程费；单位：元/公里
		StartingPriceOutsideRegion                float64 // 区域外起步价；单位：元
		StartingPriceOutsideRegionIncludeMileage  float64 // 区域外起步价包含里程；单位：公里
		StartingPriceOutsideRegionIncludeDuration int     // 区域外起步价包含时长；单位：分钟
		MileagePriceOutsideRegion                 float64 // 区域外里程费；单位：元/公里
		DurationPrice                             float64 // 时长费；单位：元/分钟
		FreeWaitingDuration                       int     // 免费等候时长；单位：分钟
		WaitingPrice                              int     // 等候费；单位：元/分钟
	}
)
