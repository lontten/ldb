package main

import (
	"example/dbinit"
	"fmt"
	"log"

	"github.com/lontten/lcore/v2/types"
	"github.com/lontten/ldb/v2"
)

// demoWhere 演示 W() 条件构造器常用组合。
func demoWhere() error {
	wb := ldb.W().
		Eq("age", 18, true).
		NotEq("name", "blocked").
		In("id", []int{1, 2, 3}).
		Like(types.NewString("tom"), "name").
		Or(ldb.W().IsNull("age"))

	users, err := ldb.List[User](dbinit.MustDB(), wb, ldb.E().
		OrderBy("id").
		Limit(10).
		ShowSql(),
	)
	if err != nil {
		return err
	}
	fmt.Printf("Where 组合查询，共 %d 条\n", len(users))
	return nil
}

func runWhereDemo() {
	if err := demoWhere(); err != nil {
		log.Fatal(err)
	}
}
