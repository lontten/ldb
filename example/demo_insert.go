package main

import (
	"example/dbinit"
	"fmt"
	"log"

	"github.com/lontten/lcore/v2/types"
	"github.com/lontten/ldb/v2"
)

// demoInsert 演示基础插入与唯一键冲突时更新。
func demoInsert() error {
	user := User{
		Name: types.NewString("tom"),
		Age:  types.NewInt(18),
	}
	num, err := ldb.Insert(dbinit.MustDB(), &user, ldb.E().
		WhenDuplicateKey("name").DoUpdate().
		ShowSql(),
	)
	if err != nil {
		return err
	}
	fmt.Printf("插入成功，影响行数: %d，id: %v\n", num, user.Id)
	return nil
}

// demoInsertTx 演示事务内多次插入后提交。
func demoInsertTx() error {
	tx, err := dbinit.MustDB().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	u1 := User{Name: types.NewString("tx-user-1")}
	if _, err := ldb.Insert(tx, &u1, ldb.E().ShowSql()); err != nil {
		return fmt.Errorf("插入 u1 失败: %w", err)
	}

	u2 := User{Name: types.NewString("tx-user-2")}
	if _, err := ldb.Insert(tx, &u2, ldb.E().ShowSql()); err != nil {
		return fmt.Errorf("插入 u2 失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}
	fmt.Println("事务提交成功")
	return nil
}

func runInsertDemo(name string) {
	var err error
	switch name {
	case "insert":
		err = demoInsert()
	case "insert-tx":
		err = demoInsertTx()
	default:
		log.Fatalf("未知 insert 子命令: %s", name)
	}
	if err != nil {
		log.Fatal(err)
	}
}
