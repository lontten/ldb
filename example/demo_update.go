package main

import (
	"example/dbinit"
	"fmt"
	"log"

	"github.com/lontten/lcore/v2/types"
	"github.com/lontten/ldb/v2"
)

// demoUpdate 演示按主键更新与按条件更新。
func demoUpdate() error {
	// 按主键更新
	user := User{
		Id:   types.NewInt(1),
		Name: types.NewString("tom-updated"),
	}
	num, err := ldb.UpdateByPrimaryKey(dbinit.MustDB(), &user, ldb.E().ShowSql())
	if err != nil {
		return err
	}
	fmt.Printf("按主键更新，影响行数: %d\n", num)

	// 按条件更新
	patch := User{Name: types.NewString("condition-updated")}
	num, err = ldb.Update(dbinit.MustDB(), &patch, ldb.W().
		Eq("id", 1).
		In("id", []int{1, 2}).
		Gt("id", 0).
		IsNull("age").
		Like(types.NewString("tom"), "name"),
		ldb.E().SetNull("age").ShowSql(),
	)
	if err != nil {
		return err
	}
	fmt.Printf("按条件更新，影响行数: %d\n", num)
	return nil
}

func runUpdateDemo() {
	if err := demoUpdate(); err != nil {
		log.Fatal(err)
	}
}
