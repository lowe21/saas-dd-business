package region

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Location 区域定位
//
// 参数:
//   - ctx: 上下文
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
//   - out.RegionID: 区域编号
//   - err: 错误
func (r *Region) Location(ctx context.Context, in *dto.RegionLocationIn) (out *dto.RegionLocationOut, err error) {
	point := fmt.Sprintf("POINT(%f %f)", in.Longitude, in.Latitude)

	regionEntities, err := model.FindAll[po.Region](ctx, dao.Region, model.WithFields(
		dao.Region.RegionId,
	), model.WithCondition(gdb.Map{
		model.WherePointInPolygon(dao.Region.RegionFence): []string{point, point},
		dao.Region.Status: true,
	}), model.WithOrder(
		dao.Region.Sort, model.Asc,
	), model.WithOrder(
		dao.Region.Id, model.Desc,
	), model.WithLimit(1))
	if err != nil {
		return
	}
	if len(regionEntities) > 0 {
		return &dto.RegionLocationOut{
			RegionID: regionEntities[0].RegionId,
		}, nil
	}

	lbsParseCoordinatesOut, err := service.LBS().ParseCoordinates(ctx, &dto.LBSParseCoordinatesIn{
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
	})
	if err != nil {
		return
	}

	regionEntity, err := model.FindOne[po.Region](ctx, dao.Region, model.WithUK(
		dao.Region.RegionCode, lbsParseCoordinatesOut.AdCode,
	))
	if err != nil {
		return
	}
	if regionEntity == nil || !gconv.Bool(regionEntity.Status) {
		if !gstr.HasSuffix(lbsParseCoordinatesOut.AdCode, "00") {
			regionEntity, err = model.FindOne[po.Region](ctx, dao.Region, model.WithUK(
				dao.Region.RegionCode, lbsParseCoordinatesOut.AdCode[:len(lbsParseCoordinatesOut.AdCode)-2]+"00",
			))
			if err != nil {
				return
			}
		}
	}
	if regionEntity == nil || !gconv.Bool(regionEntity.Status) {
		err = errcode.New(errcode.ErrValidationFailed, "抱歉，当前区域暂未开通服务")
		return
	}

	return &dto.RegionLocationOut{
		RegionID: regionEntity.RegionId,
	}, nil
}
