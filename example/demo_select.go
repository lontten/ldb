package main

import (
	"example/dbinit"
	"fmt"
	"log"

	"github.com/lontten/lcore/v2/types"
	"github.com/lontten/ldb/v2"
)

// demoSelect 演示 First、List、Has、Count。
func demoSelect() error {
	user, err := ldb.First[User](dbinit.MustDB(), ldb.W().PrimaryKey(1), ldb.E().ShowSql())
	if err != nil {
		return err
	}
	if user != nil {
		fmt.Printf("First: id=%v name=%v\n", user.Id, user.Name)
	} else {
		fmt.Println("First: 未找到记录")
	}

	users, err := ldb.List[User](dbinit.MustDB(), ldb.W().Model(UserWhere{
		Name: types.NewString("tom"),
	}), ldb.E().ShowSql())
	if err != nil {
		return err
	}
	fmt.Printf("List: 共 %d 条\n", len(users))

	has, err := ldb.Has[User](dbinit.MustDB(), ldb.W().Eq("name", "tom"), ldb.E().ShowSql())
	if err != nil {
		return err
	}
	fmt.Printf("Has: %v\n", has)

	count, err := ldb.Count[User](dbinit.MustDB(), ldb.W().Gt("id", 0), ldb.E().ShowSql())
	if err != nil {
		return err
	}
	fmt.Printf("Count: %d\n", count)
	return nil
}

// demoGetOrInsert 演示不存在则插入。
func demoGetOrInsert() error {
	candidate := User{Name: types.NewString("get-or-insert-user")}
	result, err := ldb.GetOrInsert[User](dbinit.MustDB(),
		ldb.W().Eq("name", "get-or-insert-user"),
		&candidate,
		ldb.E().ShowSql(),
	)
	if err != nil {
		return err
	}
	fmt.Printf("GetOrInsert: id=%v name=%v\n", result.Id, result.Name)

	exists, err := ldb.HasOrInsert(dbinit.MustDB(),
		ldb.W().Eq("name", "has-or-insert-user"),
		&User{Name: types.NewString("has-or-insert-user")},
		ldb.E().ShowSql(),
	)
	if err != nil {
		return err
	}
	fmt.Printf("HasOrInsert 记录已存在: %v\n", exists)
	return nil
}

func runSelectDemo(name string) {
	var err error
	switch name {
	case "select":
		err = demoSelect()
	case "get-or-insert":
		err = demoGetOrInsert()
	default:
		log.Fatalf("未知 select 子命令: %s", name)
	}
	if err != nil {
		log.Fatal(err)
	}
}
