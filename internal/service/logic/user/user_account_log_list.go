package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// AccountLogList 用户账户日志列表
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (u *User) AccountLogList(ctx context.Context, in *dto.UserAccountLogListIn) (out *dto.UserAccountLogListOut, err error) {
	entities, totalCount, err := model.FindList[po.UserAccountLog](ctx, dao.UserAccountLog, model.WithFields(
		dao.UserAccountLog.OperatorId, dao.UserAccountLog.OperatorType, dao.UserAccountLog.OperatorName, dao.UserAccountLog.Type, dao.UserAccountLog.Amount, dao.UserAccountLog.Describe, dao.UserAccountLog.RelatedId, dao.UserAccountLog.CreatedAt,
	), model.WithCondition(gdb.Map{
		dao.UserAccountLog.UserId: in.UserID,
	}), model.WithOrder(
		dao.UserAccountLog.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.UserAccountLog.Id, model.Asc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.UserAccountLogItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.UserAccountLogItem{
			OperatorID:   entity.OperatorId,
			OperatorType: entity.OperatorType,
			OperatorName: entity.OperatorName,
			Type:         entity.Type,
			Amount:       entity.Amount,
			Describe:     entity.Describe,
			RelatedID:    entity.RelatedId,
			CreatedAt:    entity.CreatedAt,
		}
	}

	return &dto.UserAccountLogListOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
