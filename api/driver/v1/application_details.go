package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	ApplicationDetailsReq struct {
		g.Meta `method:"post" path:"/application/details" auth:"true" security:"jwt" tags:"司机" summary:"入驻申请详情"`
		*jwt.Payload
	}
	ApplicationDetailsRes struct {
		Info    *ApplicationInfo      `json:"info"    description:"申请信息"`
		LogList []*ApplicationLogItem `json:"logList" description:"日志列表"`
	}
	ApplicationInfo struct {
		ApplicationID            string `json:"applicationID"            description:"申请编号"`
		RegionID                 string `json:"regionID"                 description:"区域编号"`
		Name                     string `json:"name"                     description:"名称"`
		Gender                   string `json:"gender"                   description:"性别；MALE=男，FEMALE=女"`
		Address                  string `json:"address"                  description:"住址"`
		IDCardNumber             string `json:"idCardNumber"             description:"身份证号码"`
		IDCardStartDate          string `json:"idCardStartDate"          description:"身份证有效期起始日期"`
		IDCardEndDate            string `json:"idCardEndDate"            description:"身份证有效期结束日期"`
		IDCardIsLongterm         bool   `json:"idCardIsLongterm"         description:"身份证是否长期"`
		IDCardPortrait           string `json:"idCardPortrait"           description:"身份证人像面照片"`
		IDCardNational           string `json:"idCardNational"           description:"身份证国徽面照片"`
		IDCardHandheld           string `json:"idCardHandheld"           description:"身份证手持照片"`
		DriverLicenseType        string `json:"driverLicenseType"        description:"驾驶证类型"`
		DriverLicenseIssueDate   string `json:"driverLicenseIssueDate"   description:"驾驶证领取日期"`
		DriverLicenseExpiryDate  string `json:"driverLicenseExpiryDate"  description:"驾驶证到期日期"`
		DriverLicenseIsLongterm  bool   `json:"driverLicenseIsLongterm"  description:"驾驶证是否长期"`
		DriverLicenseOriginal    string `json:"driverLicenseOriginal"    description:"驾驶证正本照片"`
		DriverLicenseCopy        string `json:"driverLicenseCopy"        description:"驾驶证副本照片"`
		NoCriminalLetter         string `json:"noCriminalLetter"         description:"无犯罪记录证明照片"`
		UrgentContactPhoneNumber string `json:"urgentContactPhoneNumber" description:"紧急联系人手机号码"`
		UrgentContactName        string `json:"urgentContactName"        description:"紧急联系人名称"`
		Status                   string `json:"status"                   description:"状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回"`
		RejectReason             string `json:"rejectReason"             description:"驳回原因"`
		CreatedAt                string `json:"createdAt"                description:"创建时间"`
	}
	ApplicationLogItem struct {
		OperatorID   string `json:"operatorID"   description:"操作人编号"`
		OperatorType string `json:"operatorType" description:"操作人类型；DRIVER=司机，ADMIN=管理员"`
		OperatorName string `json:"operatorName" description:"操作人名称"`
		Title        string `json:"title"        description:"标题"`
		Content      string `json:"content"      description:"内容"`
		CreatedAt    string `json:"createdAt"    description:"创建时间"`
	}
)
