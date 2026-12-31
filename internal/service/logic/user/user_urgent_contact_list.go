package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// UrgentContactList 用户紧急联系人列表
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.List: 列表
//   - err: 错误
func (u *User) UrgentContactList(ctx context.Context, in *dto.UserUrgentContactListIn) (out *dto.UserUrgentContactListOut, err error) {
	entities, err := model.FindAll[po.UserUrgentContact](ctx, dao.UserUrgentContact, model.WithFields(
		dao.UserUrgentContact.PhoneNumber, dao.UserUrgentContact.Name,
	), model.WithCondition(gdb.Map{
		dao.UserUrgentContact.UserId: in.UserID,
	}), model.WithOrder(
		dao.UserUrgentContact.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.UserUrgentContact.Id, model.Asc,
	))
	if err != nil {
		return
	}

	list := make([]*dto.UserUrgentContactItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.UserUrgentContactItem{
			PhoneNumber: entity.PhoneNumber,
			Name:        entity.Name,
		}
	}

	return &dto.UserUrgentContactListOut{
		List: list,
	}, nil
}
