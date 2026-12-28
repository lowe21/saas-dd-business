package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderTrackList(ctx context.Context, req *v1.OrderTrackListReq) (res *v1.OrderTrackListRes, err error) {
	out, err := service.Order().TrackList(ctx, &dto.OrderTrackListIn{
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	list := make([]*v1.OrderTrackItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.OrderTrackItem{
			Longitude: item.Longitude,
			Latitude:  item.Latitude,
			Distance:  item.Distance,
			Timestamp: item.Timestamp,
		}
	}

	return &v1.OrderTrackListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
