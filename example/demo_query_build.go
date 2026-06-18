package main

import (
	"example/dbinit"
	"fmt"
	"log"

	"github.com/lontten/ldb/v2"
)

// demoQueryBuild 演示 QueryBuild 自定义 SELECT（联表、原生 WHERE）。
func demoQueryBuild() error {
	list, err := ldb.QueryBuild[User](dbinit.MustDB()).ShowSql().
		Select("u.id").
		Select("u.name").
		Select("u.age").
		From("t_user u").
		BoolWhere(true, "u.name LIKE ?", "%tom%").
		OrderDescBy("u.id").
		Limit(20).
		List()
	if err != nil {
		return err
	}
	fmt.Printf("QueryBuild 查询，共 %d 条\n", len(list))
	for _, u := range list {
		fmt.Printf("  id=%v name=%v age=%v\n", u.Id, u.Name, u.Age)
	}
	return nil
}

func runQueryBuildDemo() {
	if err := demoQueryBuild(); err != nil {
		log.Fatal(err)
	}
}
