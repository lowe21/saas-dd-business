package region

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/text/gstr"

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
//   - in.RegionID: 区域编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.RegionName: 区域名称
//   - out.RuleID: 规则编号
//   - err: 错误
func (r *Region) Location(ctx context.Context, in *dto.RegionLocationIn) (out *dto.RegionLocationOut, err error) {
	if in.RegionID != "" {
		regionInfoOut, modErr := service.Region().InfoOrNil(ctx, &dto.RegionInfoIn{
			RegionID: in.RegionID,
		})
		if modErr != nil {
			err = modErr
			return
		}
		if regionInfoOut == nil || !regionInfoOut.Status {
			err = errcode.New(errcode.ErrValidationFailed, "当前区域暂未开通服务")
			return
		}

		out = &dto.RegionLocationOut{
			RegionID:   in.RegionID,
			RegionName: regionInfoOut.RegionName,
			RuleID:     regionInfoOut.RuleID,
		}
		return
	}

	point := fmt.Sprintf("POINT(%f %f)", in.Longitude, in.Latitude)

	regionEntities, err := model.FindAll[po.Region](ctx, dao.Region, model.WithFields(
		dao.Region.RegionId, dao.Region.RegionName, dao.Region.RuleId,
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
		out = &dto.RegionLocationOut{
			RegionID:   regionEntities[0].RegionId,
			RegionName: regionEntities[0].RegionName,
			RuleID:     regionEntities[0].RuleId,
		}
		return
	}

	lbsParseCoordinatesOut, err := service.LBS().ParseCoordinates(ctx, &dto.LBSParseCoordinatesIn{
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
	})
	if err != nil {
		return
	}

	regionInfoOut, err := service.Region().InfoByRegionCodeOrNil(ctx, &dto.RegionInfoByRegionCodeIn{
		RegionCode: lbsParseCoordinatesOut.AdCode,
	})
	if err != nil {
		return
	}
	if regionInfoOut == nil || !regionInfoOut.Status {
		if !gstr.HasSuffix(lbsParseCoordinatesOut.AdCode, "00") {
			regionInfoOut, err = service.Region().InfoByRegionCodeOrNil(ctx, &dto.RegionInfoByRegionCodeIn{
				RegionCode: lbsParseCoordinatesOut.AdCode[:len(lbsParseCoordinatesOut.AdCode)-2] + "00",
			})
			if err != nil {
				return
			}
		}
	}
	if regionInfoOut == nil || !regionInfoOut.Status {
		err = errcode.New(errcode.ErrValidationFailed, "当前区域暂未开通服务")
		return
	}

	return &dto.RegionLocationOut{
		RegionID:   regionInfoOut.RegionID,
		RegionName: regionInfoOut.RegionName,
		RuleID:     regionInfoOut.RuleID,
	}, nil
}
