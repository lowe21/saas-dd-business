// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverDocument is the golang structure of table dd_driver_document for DAO operations like Where/Data.
type DriverDocument struct {
	g.Meta                  `orm:"table:dd_driver_document, do:true"`
	Id                      any         // 自增编号
	DriverId                any         // 司机编号
	IdCardNumber            any         // 身份证号码
	IdCardStartDate         *gtime.Time // 身份证有效期起始日期
	IdCardEndDate           *gtime.Time // 身份证有效期结束日期
	IdCardIsLongterm        any         // 身份证是否长期；0=否，1=是
	IdCardPortrait          any         // 身份证人像面照片
	IdCardNational          any         // 身份证国徽面照片
	IdCardHandheld          any         // 身份证手持照片
	DriverLicenseType       any         // 驾驶证类型
	DriverLicenseIssueDate  *gtime.Time // 驾驶证领取日期
	DriverLicenseExpiryDate *gtime.Time // 驾驶证到期日期
	DriverLicenseIsLongterm any         // 驾驶证是否长期；0=否，1=是
	DriverLicenseOriginal   any         // 驾驶证正本照片
	DriverLicenseCopy       any         // 驾驶证副本照片
	NoCriminalLetter        any         // 无犯罪记录证明照片
	CreatedAt               *gtime.Time // 创建时间
	UpdatedAt               *gtime.Time // 更新时间
	Version                 any         // 乐观锁版本号
}
