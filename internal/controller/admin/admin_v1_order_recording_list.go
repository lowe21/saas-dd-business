package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderRecordingList(ctx context.Context, req *v1.OrderRecordingListReq) (res *v1.OrderRecordingListRes, err error) {
	out, err := service.Order().RecordingListByAdmin(ctx, &dto.OrderRecordingListByAdminIn{
		OrderID:      req.OrderID,
		UploaderType: req.UploaderType,
		PageNo:       req.PageNo,
		PageSize:     req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.OrderRecordingItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.OrderRecordingItem{
			RecordingFile:     item.RecordingFile,
			RecordingDuration: item.RecordingDuration,
			CreatedAt:         item.CreatedAt.String(),
		}
	}

	return &v1.OrderRecordingListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
