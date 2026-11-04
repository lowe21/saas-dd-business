// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// User is the golang structure of table dd_user for DAO operations like Where/Data.
type User struct {
	g.Meta        `orm:"table:dd_user, do:true"`
	Id            any         // 自增编号
	UserId        any         // 用户编号
	PhoneNumber   any         // 手机号码
	Name          any         // 名称
	Gender        any         // 性别；MALE=男，FEMALE=女
	TokenId       any         // 令牌编号
	SessionKey    any         // 会话密钥
	Status        any         // 状态；NORMAL=正常，DISABLED=已禁用
	DisableReason any         // 禁用原因
	CreateReason  any         // 创建原因
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	Version       any         // 乐观锁版本号
}
