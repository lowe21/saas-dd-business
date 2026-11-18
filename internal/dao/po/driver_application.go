// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverApplication is the golang structure for table driver_application.
type DriverApplication struct {
	Id                       uint64      `json:"id"                          orm:"id"                          ` // 自增编号
	ApplicationId            string      `json:"application_id"              orm:"application_id"              ` // 申请编号
	DriverId                 string      `json:"driver_id"                   orm:"driver_id"                   ` // 司机编号
	RegionId                 string      `json:"region_id"                   orm:"region_id"                   ` // 区域编号
	Name                     string      `json:"name"                        orm:"name"                        ` // 名称
	Gender                   string      `json:"gender"                      orm:"gender"                      ` // 性别；MALE=男，FEMALE=女
	Address                  string      `json:"address"                     orm:"address"                     ` // 住址
	IdCardNumber             string      `json:"id_card_number"              orm:"id_card_number"              ` // 身份证号码
	IdCardStartDate          *gtime.Time `json:"id_card_start_date"          orm:"id_card_start_date"          ` // 身份证有效期起始日期
	IdCardEndDate            *gtime.Time `json:"id_card_end_date"            orm:"id_card_end_date"            ` // 身份证有效期结束日期
	IdCardIsLongterm         int         `json:"id_card_is_longterm"         orm:"id_card_is_longterm"         ` // 身份证是否长期；0=否，1=是
	IdCardPortrait           string      `json:"id_card_portrait"            orm:"id_card_portrait"            ` // 身份证人像面照片
	IdCardNational           string      `json:"id_card_national"            orm:"id_card_national"            ` // 身份证国徽面照片
	IdCardHandheld           string      `json:"id_card_handheld"            orm:"id_card_handheld"            ` // 身份证手持照片
	DriverLicenseType        string      `json:"driver_license_type"         orm:"driver_license_type"         ` // 驾驶证类型
	DriverLicenseIssueDate   *gtime.Time `json:"driver_license_issue_date"   orm:"driver_license_issue_date"   ` // 驾驶证领取日期
	DriverLicenseExpiryDate  *gtime.Time `json:"driver_license_expiry_date"  orm:"driver_license_expiry_date"  ` // 驾驶证到期日期
	DriverLicenseIsLongterm  int         `json:"driver_license_is_longterm"  orm:"driver_license_is_longterm"  ` // 驾驶证是否长期；0=否，1=是
	DriverLicenseOriginal    string      `json:"driver_license_original"     orm:"driver_license_original"     ` // 驾驶证正本照片
	DriverLicenseCopy        string      `json:"driver_license_copy"         orm:"driver_license_copy"         ` // 驾驶证副本照片
	NoCriminalLetter         string      `json:"no_criminal_letter"          orm:"no_criminal_letter"          ` // 无犯罪记录证明照片
	UrgentContactPhoneNumber string      `json:"urgent_contact_phone_number" orm:"urgent_contact_phone_number" ` // 紧急联系人手机号码
	UrgentContactName        string      `json:"urgent_contact_name"         orm:"urgent_contact_name"         ` // 紧急联系人名称
	Status                   string      `json:"status"                      orm:"status"                      ` // 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
	RejectReason             string      `json:"reject_reason"               orm:"reject_reason"               ` // 驳回原因
	ReviewerId               string      `json:"reviewer_id"                 orm:"reviewer_id"                 ` // 审核人编号
	ReviewerName             string      `json:"reviewer_name"               orm:"reviewer_name"               ` // 审核人名称
	ReviewedAt               *gtime.Time `json:"reviewed_at"                 orm:"reviewed_at"                 ` // 审核时间
	CreatedAt                *gtime.Time `json:"created_at"                  orm:"created_at"                  ` // 创建时间
	UpdatedAt                *gtime.Time `json:"updated_at"                  orm:"updated_at"                  ` // 更新时间
	Version                  int         `json:"version"                     orm:"version"                     ` // 乐观锁版本号
}
