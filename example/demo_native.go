package main

import (
	"example/dbinit"
	"fmt"
	"log"

	"github.com/lontten/ldb/v2"
)

// demoNative 演示 NativeQuery 与 Prepare/StmtQuery（MySQL ? 占位符）。
func demoNative() error {
	user, err := ldb.NativeQuery[User](dbinit.MustDB(),
		"SELECT id, name, age FROM t_user WHERE id = ?", 1,
	).One()
	if err != nil {
		return err
	}
	if user != nil {
		fmt.Printf("NativeQuery One: id=%v name=%v\n", user.Id, user.Name)
	}

	stmt, err := ldb.Prepare(dbinit.MustDB(), "SELECT id, name FROM t_user WHERE id > ?")
	if err != nil {
		return err
	}

	var list []User
	rowsNum, err := ldb.StmtQuery[User](stmt, 0).ScanList(&list)
	if err != nil {
		return err
	}
	fmt.Printf("StmtQuery ScanList: %d 行\n", rowsNum)
	return nil
}

func runNativeDemo() {
	if err := demoNative(); err != nil {
		log.Fatal(err)
	}
}
