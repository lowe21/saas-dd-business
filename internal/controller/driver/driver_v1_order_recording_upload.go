package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderRecordingUpload(ctx context.Context, req *v1.OrderRecordingUploadReq) (res *v1.OrderRecordingUploadRes, err error) {
	if _, err = service.Order().RecordingUploadByDriver(ctx, &dto.OrderRecordingUploadByDriverIn{
		DriverID:          req.IdentityID,
		OrderID:           req.OrderID,
		RecordingFile:     req.RecordingFile,
		RecordingDuration: req.RecordingDuration,
	}); err != nil {
		return
	}

	return &v1.OrderRecordingUploadRes{}, nil
}
