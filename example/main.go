package main

import (
	"fmt"
	"os"
)

// example 提供 ldb v2 可运行教学示例。
//
//	 go run .              打印用法
//	 go run . insert       基础插入
//	 go run . insert-tx    事务插入
//	 go run . update       更新
//	 go run . delete       删除
//	 go run . select       查询
//	 go run . get-or-insert  不存在则插入
//	 go run . where        条件构造器
//	 go run . query-build  自定义 SQL 构建
//	 go run . native       原生 SQL / 预编译
func main() {
	demos := map[string]func(){
		"insert":         func() { runInsertDemo("insert") },
		"insert-tx":      func() { runInsertDemo("insert-tx") },
		"update":         runUpdateDemo,
		"delete":         runDeleteDemo,
		"select":         func() { runSelectDemo("select") },
		"get-or-insert":  func() { runSelectDemo("get-or-insert") },
		"where":          runWhereDemo,
		"query-build":    runQueryBuildDemo,
		"native":         runNativeDemo,
	}

	if len(os.Args) < 2 {
		printUsage(demos)
		return
	}

	name := os.Args[1]
	fn, ok := demos[name]
	if !ok {
		fmt.Printf("未知命令: %s\n\n", name)
		printUsage(demos)
		os.Exit(1)
	}
	fn()
}

func printUsage(demos map[string]func()) {
	fmt.Println("ldb v2 示例用法:")
	fmt.Println("  环境变量见 example/dbinit/db.go")
	fmt.Println()
	fmt.Println("  go run . <command>")
	fmt.Println()
	names := []string{
		"insert", "insert-tx", "update", "delete",
		"select", "get-or-insert", "where", "query-build", "native",
	}
	for _, name := range names {
		if _, ok := demos[name]; ok {
			fmt.Printf("    %-16s\n", name)
		}
	}
}
