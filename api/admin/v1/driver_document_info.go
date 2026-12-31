package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverDocumentInfoReq struct {
		g.Meta `method:"post" path:"/driver/document/info" auth:"true" security:"jwt" tags:"管理员" summary:"司机证件信息"`
		*jwt.Payload
		DriverID string `json:"driverID" valid:"required" description:"司机编号"`
	}
	DriverDocumentInfoRes struct {
		IDCardNumber            string `json:"idCardNumber"             description:"身份证号码"`
		IDCardStartDate         string `json:"idCardStartDate"          description:"身份证有效期起始日期"`
		IDCardEndDate           string `json:"idCardEndDate"            description:"身份证有效期结束日期"`
		IDCardIsLongterm        bool   `json:"idCardIsLongterm"         description:"身份证是否长期"`
		IDCardPortrait          string `json:"idCardPortrait"           description:"身份证人像面照片"`
		IDCardNational          string `json:"idCardNational"           description:"身份证国徽面照片"`
		IDCardHandheld          string `json:"idCardHandheld"           description:"身份证手持照片"`
		DriverLicenseType       string `json:"driverLicenseType"        description:"驾驶证类型"`
		DriverLicenseIssueDate  string `json:"driverLicenseIssueDate"   description:"驾驶证领取日期"`
		DriverLicenseExpiryDate string `json:"driverLicenseExpiryDate"  description:"驾驶证到期日期"`
		DriverLicenseIsLongterm bool   `json:"driverLicenseIsLongterm"  description:"驾驶证是否长期"`
		DriverLicenseOriginal   string `json:"driverLicenseOriginal"    description:"驾驶证正本照片"`
		DriverLicenseCopy       string `json:"driverLicenseCopy"        description:"驾驶证副本照片"`
		NoCriminalLetter        string `json:"noCriminalLetter"         description:"无犯罪记录证明照片"`
	}
)
