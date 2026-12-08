// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"saas-dd-business/internal/dao/internal"
	"saas-dd-business/internal/dao/po"
)

type FileDao struct {
	*internal.FileDao
	internal.FileColumns
}

var File = func() *FileDao {
	dao := internal.NewFileDao()

	return &FileDao{
		FileDao:     dao,
		FileColumns: dao.Columns(),
	}
}()

func (f *FileDao) Ctx(ctx context.Context) *gdb.Model {
	model := f.FileDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, f.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (f *FileDao) Entity() *po.File {
	return nil
}
