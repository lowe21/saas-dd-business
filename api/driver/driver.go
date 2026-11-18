// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
)

type IDriverV1 interface {
	ApplicationInfo(ctx context.Context, req *v1.ApplicationInfoReq) (res *v1.ApplicationInfoRes, err error)
	ApplicationLog(ctx context.Context, req *v1.ApplicationLogReq) (res *v1.ApplicationLogRes, err error)
	ApplicationSubmit(ctx context.Context, req *v1.ApplicationSubmitReq) (res *v1.ApplicationSubmitRes, err error)
	BasicInfo(ctx context.Context, req *v1.BasicInfoReq) (res *v1.BasicInfoRes, err error)
}
