// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package {{.TplPackageName}}

import (
    "context"

	"github.com/gogf/gf/v2/database/gdb"

	"{{.TplImportPrefix}}/internal"
	"{{.TplImportPrefix}}/po"
)

type {{.TplTableNameCamelCase}}Dao struct {
	*internal.{{.TplTableNameCamelCase}}Dao
    internal.{{.TplTableNameCamelCase}}Columns
}

var {{.TplTableNameCamelCase}} = func() *{{.TplTableNameCamelCase}}Dao {
{{- if .TplTableSharding}}
    dao := internal.New{{.TplTableNameCamelCase}}Dao({{.TplTableNameCamelLowerCase}}ShardingHandler)
{{else}}
    dao := internal.New{{.TplTableNameCamelCase}}Dao()
{{end}}

    return &{{.TplTableNameCamelCase}}Dao{
        {{.TplTableNameCamelCase}}Dao: dao,
        {{.TplTableNameCamelCase}}Columns: dao.Columns(),
    }
}()

{{if .TplTableSharding -}}
func {{.TplTableNameCamelLowerCase}}ShardingHandler(model *gdb.Model) *gdb.Model {
	return model.Sharding(gdb.ShardingConfig{
		Table: gdb.ShardingTableConfig{
			Enable: true,
			Prefix: "{{.TplTableShardingPrefix}}",
			Rule: nil,
        },
		Schema: gdb.ShardingSchemaConfig{},
	})
}
{{- end}}

{{$receiver := substr 0 1 .TplTableNameCamelCase | tolower}}

func ({{$receiver}} *{{.TplTableNameCamelCase}}Dao) Ctx(ctx context.Context) *gdb.Model {
	model := {{$receiver}}.{{.TplTableNameCamelCase}}Dao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, {{$receiver}}.Group()); tx != nil {
        model = model.TX(tx)
	}

	return model
}

func ({{$receiver}} *{{.TplTableNameCamelCase}}Dao) Entity() *po.{{.TplTableNameCamelCase}} {
	return nil
}
