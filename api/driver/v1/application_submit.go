package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	ApplicationSubmitReq struct {
		g.Meta `method:"post" path:"/application/submit" auth:"true" security:"jwt" tags:"司机" summary:"提交入驻申请"`
		*jwt.Payload
		RegionID                 string `json:"regionID"                 valid:"required"                                                                                 description:"区域编号"`
		Name                     string `json:"name"                     valid:"required|max-length:20"                                                                   description:"名称"`
		Gender                   string `json:"gender"                   valid:"required|in:MALE,FEMALE"                                                                  description:"性别；MALE=男，FEMALE=女"`
		Address                  string `json:"address"                  valid:"required|max-length:100"                                                                  description:"住址"`
		IDCardNumber             string `json:"idCardNumber"             valid:"required|resident-id"                                                                     description:"身份证号码"`
		IDCardStartDate          string `json:"idCardStartDate"          valid:"required|date-format:Y-m-d"                                                               description:"身份证有效期起始日期"`
		IDCardEndDate            string `json:"idCardEndDate"            valid:"required-if:idCardIsLongterm,false|date-format:Y-m-d|after:idCardStartDate"               description:"身份证有效期结束日期"`
		IDCardIsLongterm         bool   `json:"idCardIsLongterm"         valid:"required|boolean"                                                                         description:"身份证是否长期"`
		IDCardPortrait           string `json:"idCardPortrait"           valid:"required"                                                                                 description:"身份证人像面照片"`
		IDCardNational           string `json:"idCardNational"           valid:"required"                                                                                 description:"身份证国徽面照片"`
		IDCardHandheld           string `json:"idCardHandheld"           valid:"required"                                                                                 description:"身份证手持照片"`
		DriverLicenseType        string `json:"driverLicenseType"        valid:"required|in:A1,A2,A3,B1,B2,C1"                                                            description:"驾驶证类型"`
		DriverLicenseIssueDate   string `json:"driverLicenseIssueDate"   valid:"required|date-format:Y-m-d"                                                               description:"驾驶证领取日期"`
		DriverLicenseExpiryDate  string `json:"driverLicenseExpiryDate"  valid:"required-if:driverLicenseIsLongterm,false|date-format:Y-m-d|after:driverLicenseIssueDate" description:"驾驶证到期日期"`
		DriverLicenseIsLongterm  bool   `json:"driverLicenseIsLongterm"  valid:"required|boolean"                                                                         description:"驾驶证是否长期"`
		DriverLicenseOriginal    string `json:"driverLicenseOriginal"    valid:"required"                                                                                 description:"驾驶证正本照片"`
		DriverLicenseCopy        string `json:"driverLicenseCopy"        valid:"required"                                                                                 description:"驾驶证副本照片"`
		NoCriminalLetter         string `json:"noCriminalLetter"         valid:"required"                                                                                 description:"无犯罪记录证明照片"`
		UrgentContactPhoneNumber string `json:"urgentContactPhoneNumber" valid:"required|phone-loose"                                                                     description:"紧急联系人手机号码"`
		UrgentContactName        string `json:"urgentContactName"        valid:"required|max-length:20"                                                                   description:"紧急联系人名称"`
	}
	ApplicationSubmitRes struct {
		ApplicationID string `json:"applicationID" description:"申请编号"`
	}
)
