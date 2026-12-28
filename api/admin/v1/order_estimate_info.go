package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderEstimateInfoReq struct {
		g.Meta `method:"post" path:"/order/estimate/info" auth:"true" security:"jwt" tags:"管理员" summary:"订单预估信息"`
		*jwt.Payload
		EstimateID string `json:"estimateID" valid:"required" description:"预估编号"`
	}
	OrderEstimateInfoRes struct {
		EstimateMileage  float64              `json:"estimateMileage"  description:"预估里程；单位：公里"`
		EstimateDuration int                  `json:"estimateDuration" description:"预估时长；单位：分钟"`
		EstimateDetails  []*OrderEstimateItem `json:"estimateDetails"  description:"预估明细"`
		EstimateAmount   float64              `json:"estimateAmount"   description:"预估金额；单位：元"`
	}
	OrderEstimateItem struct {
		FeeCode     string  `json:"feeCode"     description:"费用编码"`
		FeeName     string  `json:"feeName"     description:"费用名称"`
		FeeDescribe string  `json:"feeDescribe" description:"费用描述"`
		FeeAmount   float64 `json:"feeAmount"   description:"费用金额；单位：元"`
	}
)
