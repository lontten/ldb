package main

import (
	"github.com/lontten/ldb/v2"
)

// User 示例模型，映射表 t_user。
// 可空字段使用指针或 lcore types，零值字段在 Insert/Update 时会被忽略。
type User struct {
	Id   *int    `db:"id"`
	Name *string `db:"name"`
	Age  *int    `db:"age"`
}

func (User) TableConf() *ldb.TableConfContext {
	return ldb.TableConf("t_user").
		PrimaryKeys("id").
		FillBackAfterInsert("id")
}

// UserWhere 用于 W().Model() 条件查询，仅非 nil 字段参与 WHERE。
type UserWhere struct {
	Name *string
	Age  *int
}
