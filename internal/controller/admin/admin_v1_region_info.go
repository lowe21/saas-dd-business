package admin

import (
	"context"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) RegionInfo(ctx context.Context, req *v1.RegionInfoReq) (res *v1.RegionInfoRes, err error) {
	out, err := service.Region().Info(ctx, &dto.RegionInfoIn{
		RegionID: req.RegionID,
	})
	if err != nil {
		return
	}

	regionFence := &v1.RegionFenceGeoJSON{}
	if out.RegionFence != "" {
		if decodeErr := gjson.Unmarshal([]byte(out.RegionFence), regionFence); decodeErr != nil {
			g.Log().Error(ctx, decodeErr)
		}
	}

	return &v1.RegionInfoRes{
		RegionCode:  out.RegionCode,
		RegionName:  out.RegionName,
		RegionFence: regionFence,
		Status:      out.Status,
		Sort:        out.Sort,
	}, nil
}
