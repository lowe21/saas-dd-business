// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// DriverApplicationDao is the data access object for the table dd_driver_application.
type DriverApplicationDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  DriverApplicationColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// DriverApplicationColumns defines and stores column names for the table dd_driver_application.
type DriverApplicationColumns struct {
	Id                       string // 自增编号
	ApplicationId            string // 申请编号
	DriverId                 string // 司机编号
	RegionId                 string // 区域编号
	Name                     string // 名称
	Gender                   string // 性别；MALE=男，FEMALE=女
	Address                  string // 住址
	IdCardNumber             string // 身份证号码
	IdCardStartDate          string // 身份证有效期起始日期
	IdCardEndDate            string // 身份证有效期结束日期
	IdCardIsLongterm         string // 身份证是否长期；0=否，1=是
	IdCardPortrait           string // 身份证人像面照片
	IdCardNational           string // 身份证国徽面照片
	IdCardHandheld           string // 身份证手持照片
	DriverLicenseType        string // 驾驶证类型
	DriverLicenseIssueDate   string // 驾驶证领取日期
	DriverLicenseExpiryDate  string // 驾驶证到期日期
	DriverLicenseIsLongterm  string // 驾驶证是否长期；0=否，1=是
	DriverLicenseOriginal    string // 驾驶证正本照片
	DriverLicenseCopy        string // 驾驶证副本照片
	NoCriminalLetter         string // 无犯罪记录证明照片
	UrgentContactPhoneNumber string // 紧急联系人手机号码
	UrgentContactName        string // 紧急联系人名称
	Status                   string // 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
	RejectReason             string // 驳回原因
	ReviewerId               string // 审核人编号
	ReviewerName             string // 审核人名称
	ReviewedAt               string // 审核时间
	CreatedAt                string // 创建时间
	UpdatedAt                string // 更新时间
	Version                  string // 乐观锁版本号
}

// driverApplicationColumns holds the columns for the table dd_driver_application.
var driverApplicationColumns = DriverApplicationColumns{
	Id:                       "id",
	ApplicationId:            "application_id",
	DriverId:                 "driver_id",
	RegionId:                 "region_id",
	Name:                     "name",
	Gender:                   "gender",
	Address:                  "address",
	IdCardNumber:             "id_card_number",
	IdCardStartDate:          "id_card_start_date",
	IdCardEndDate:            "id_card_end_date",
	IdCardIsLongterm:         "id_card_is_longterm",
	IdCardPortrait:           "id_card_portrait",
	IdCardNational:           "id_card_national",
	IdCardHandheld:           "id_card_handheld",
	DriverLicenseType:        "driver_license_type",
	DriverLicenseIssueDate:   "driver_license_issue_date",
	DriverLicenseExpiryDate:  "driver_license_expiry_date",
	DriverLicenseIsLongterm:  "driver_license_is_longterm",
	DriverLicenseOriginal:    "driver_license_original",
	DriverLicenseCopy:        "driver_license_copy",
	NoCriminalLetter:         "no_criminal_letter",
	UrgentContactPhoneNumber: "urgent_contact_phone_number",
	UrgentContactName:        "urgent_contact_name",
	Status:                   "status",
	RejectReason:             "reject_reason",
	ReviewerId:               "reviewer_id",
	ReviewerName:             "reviewer_name",
	ReviewedAt:               "reviewed_at",
	CreatedAt:                "created_at",
	UpdatedAt:                "updated_at",
	Version:                  "version",
}

// NewDriverApplicationDao creates and returns a new DAO object for table data access.
func NewDriverApplicationDao(handlers ...gdb.ModelHandler) *DriverApplicationDao {
	return &DriverApplicationDao{
		group:    "default",
		table:    "dd_driver_application",
		columns:  driverApplicationColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *DriverApplicationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *DriverApplicationDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *DriverApplicationDao) Columns() DriverApplicationColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *DriverApplicationDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *DriverApplicationDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *DriverApplicationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
