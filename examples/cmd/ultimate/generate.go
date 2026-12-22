package main

import (
	"github.com/ormy-go/gen"
	"github.com/ormy-go/gen/examples/conf"
	"github.com/ormy-go/gen/examples/dal"
	"github.com/ormy-go/gen/examples/dal/model"
	"github.com/ormy-go/ormy"
)

func init() {
	dal.DB = dal.ConnectDB(conf.MySQLDSN).Debug()

	prepare(dal.DB) // prepare table for generate
}

var dataMap = map[string]func(ormy.ColumnType) (dataType string){
	"int":  func(columnType ormy.ColumnType) (dataType string) { return "int64" },
	"json": func(columnType ormy.ColumnType) string { return "json.RawMessage" },
}

func main() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "../../dal/query",
		Mode:    gen.WithDefaultQuery,

		WithUnitTest: true,

		FieldNullable:     true,
		FieldCoverable:    true,
		FieldWithIndexTag: true,
	})

	g.UseDB(dal.DB)

	g.WithDataTypeMap(dataMap)
	g.WithJSONTagNameStrategy(func(c string) string { return "-" })

	g.ApplyBasic(model.Customer{})
	g.ApplyBasic(g.GenerateAllTable()...)

	g.Execute()
}
