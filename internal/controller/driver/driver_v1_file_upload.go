package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) FileUpload(ctx context.Context, req *v1.FileUploadReq) (res *v1.FileUploadRes, err error) {
	out, err := service.File().Upload(ctx, &dto.FileUploadIn{
		File: req.File,
	})
	if err != nil {
		return
	}

	return &v1.FileUploadRes{
		FileID:  out.FileID,
		FileURL: out.FileURL,
	}, nil
}
