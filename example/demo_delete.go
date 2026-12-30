package main

import (
	"example/dbinit"
	"fmt"
	"log"

	"github.com/lontten/lcore/v2/types"
	"github.com/lontten/ldb/v2"
)

// demoDelete 演示按主键、模型、字段条件删除。
func demoDelete() error {
	num, err := ldb.Delete[User](dbinit.MustDB(), ldb.W().PrimaryKey(1), ldb.E().ShowSql())
	if err != nil {
		return err
	}
	fmt.Printf("按主键删除，影响行数: %d\n", num)

	num, err = ldb.Delete[User](dbinit.MustDB(), ldb.W().Model(UserWhere{
		Name: types.NewString("tom"),
	}), ldb.E().ShowSql())
	if err != nil {
		return err
	}
	fmt.Printf("按模型删除，影响行数: %d\n", num)

	num, err = ldb.Delete[User](dbinit.MustDB(), ldb.W().Eq("name", "orphan"), ldb.E().ShowSql())
	if err != nil {
		return err
	}
	fmt.Printf("按字段删除，影响行数: %d\n", num)
	return nil
}

func runDeleteDemo() {
	if err := demoDelete(); err != nil {
		log.Fatal(err)
	}
}
