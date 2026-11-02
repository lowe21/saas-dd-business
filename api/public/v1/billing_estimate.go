package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	BillingEstimateReq struct {
		g.Meta               `method:"post" path:"/billing/estimate" tags:"公开" summary:"计费预估"`
		OriginAddress        string  `json:"originAddress"        valid:"required|max-length:100"   description:"出发地"`
		OriginLongitude      float64 `json:"originLongitude"      valid:"required|between:-180,180" description:"出发地经度"`
		OriginLatitude       float64 `json:"originLatitude"       valid:"required|between:-90,90"   description:"出发地纬度"`
		DestinationAddress   string  `json:"destinationAddress"   valid:"required|max-length:100"   description:"目的地"`
		DestinationLongitude float64 `json:"destinationLongitude" valid:"required|between:-180,180" description:"目的地经度"`
		DestinationLatitude  float64 `json:"destinationLatitude"  valid:"required|between:-90,90"   description:"目的地纬度"`
	}
	BillingEstimateRes struct {
		EstimateMileage              float64                  `json:"estimateMileage"              description:"预估里程；单位：公里"`
		EstimateMileageInsideRegion  float64                  `json:"estimateMileageInsideRegion"  description:"预估区域内里程；单位：公里"`
		EstimateMileageOutsideRegion float64                  `json:"estimateMileageOutsideRegion" description:"预估区域外里程；单位：公里"`
		EstimateDuration             int                      `json:"estimateDuration"             description:"预估时长；单位：分钟"`
		EstimateDetails              []*BillingEstimateDetail `json:"estimateDetails"              description:"预估明细"`
		EstimateAmount               string                   `json:"estimateAmount"               description:"预估金额；单位：元"`
	}
	BillingEstimateDetail struct {
		FeeCode     string `json:"feeCode"     description:"费用编码"`
		FeeName     string `json:"feeName"     description:"费用名称"`
		FeeDescribe string `json:"feeDescribe" description:"费用描述"`
		FeeAmount   string `json:"feeAmount"   description:"费用金额；单位：元"`
	}
)
