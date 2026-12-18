// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Admin is the golang structure of table dd_admin for DAO operations like Where/Data.
type Admin struct {
	g.Meta        `orm:"table:dd_admin, do:true"`
	Id            any         // 自增编号
	AdminId       any         // 管理员编号
	PhoneNumber   any         // 手机号码
	Name          any         // 名称
	Password      any         // 密码
	Ip            any         // IP地址
	TokenId       any         // 令牌编号
	SessionKey    any         // 会话密钥
	IsRoot        any         // 是否为超级管理员；0=否，1=是
	Status        any         // 状态；NORMAL=正常，DISABLED=已禁用
	DisableReason any         // 禁用原因
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	Version       any         // 版本
}
