package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// RecordingListByAdmin 订单录音列表
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.UploaderType: 上传人类型；USER=用户，DRIVER=司机
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (o *Order) RecordingListByAdmin(ctx context.Context, in *dto.OrderRecordingListByAdminIn) (out *dto.OrderRecordingListByAdminOut, err error) {
	entities, totalCount, err := model.FindList[po.OrderRecording](ctx, dao.OrderRecording, model.WithFields(
		dao.OrderRecording.RecordingFile, dao.OrderRecording.RecordingDuration, dao.OrderRecording.CreatedAt,
	), model.WithCondition(gdb.Map{
		dao.OrderRecording.OrderId:      in.OrderID,
		dao.OrderRecording.UploaderType: in.UploaderType,
	}), model.WithOrder(
		dao.OrderRecording.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.OrderRecording.Id, model.Asc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.OrderRecordingItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.OrderRecordingItem{
			RecordingFile:     entity.RecordingFile,
			RecordingDuration: entity.RecordingDuration,
			CreatedAt:         entity.CreatedAt,
		}
	}

	return &dto.OrderRecordingListByAdminOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
