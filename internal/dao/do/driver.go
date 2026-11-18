// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Driver is the golang structure of table dd_driver for DAO operations like Where/Data.
type Driver struct {
	g.Meta        `orm:"table:dd_driver, do:true"`
	Id            any         // 自增编号
	DriverId      any         // 司机编号
	PhoneNumber   any         // 手机号码
	Name          any         // 名称
	Gender        any         // 性别；MALE=男，FEMALE=女
	Address       any         // 住址
	Rate          any         // 评分
	ServiceCount  any         // 服务次数
	ApplicationId any         // 申请编号
	TokenId       any         // 令牌编号
	SessionKey    any         // 会话密钥
	Status        any         // 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
	DisableReason any         // 禁用原因
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	Version       any         // 乐观锁版本号
}
