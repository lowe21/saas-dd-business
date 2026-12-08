package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) FileURL(ctx context.Context, req *v1.FileURLReq) (res *v1.FileURLRes, err error) {
	out, err := service.File().URL(ctx, &dto.FileURLIn{
		FileID: req.FileID,
	})
	if err != nil {
		return
	}

	return &v1.FileURLRes{
		FileURL: out.FileURL,
	}, nil
}
