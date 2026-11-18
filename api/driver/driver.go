// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
)

type IDriverV1 interface {
	BasicInfo(ctx context.Context, req *v1.BasicInfoReq) (res *v1.BasicInfoRes, err error)
}
