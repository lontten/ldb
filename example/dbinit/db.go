// Package dbinit 初始化示例数据库连接。
//
// 运行 example 前请设置以下环境变量（MySQL）：
//
//	LDB_MYSQL_HOST     例: 127.0.0.1
//	LDB_MYSQL_PORT     例: 3306
//	LDB_MYSQL_DB       例: test
//	LDB_MYSQL_USER     例: root
//	LDB_MYSQL_PWD      例: 123456
//
// 建表示例：
//
//	CREATE TABLE t_user (
//	  id   BIGINT AUTO_INCREMENT PRIMARY KEY,
//	  name VARCHAR(64),
//	  age  INT,
//	  UNIQUE KEY uk_name (name)
//	);
package dbinit

import (
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/lontten/ldb/v2"
)

var DB ldb.Engine

func init() {
	host := os.Getenv("LDB_MYSQL_HOST")
	port := os.Getenv("LDB_MYSQL_PORT")
	dbName := os.Getenv("LDB_MYSQL_DB")
	user := os.Getenv("LDB_MYSQL_USER")
	pwd := os.Getenv("LDB_MYSQL_PWD")

	if host == "" || port == "" || dbName == "" || user == "" {
		return
	}

	conf := ldb.MysqlConf{
		Host:     host,
		Port:     port,
		DbName:   dbName,
		User:     user,
		Password: pwd,
	}
	db, err := ldb.Connect(conf, nil)
	if err != nil {
		fmt.Printf("连接数据库失败: %v\n", err)
		os.Exit(1)
	}
	DB = db
}

// MustDB 返回已初始化的数据库连接，未配置环境变量时退出。
func MustDB() ldb.Engine {
	if DB == nil {
		fmt.Println("缺少 MySQL 环境变量，请设置 LDB_MYSQL_HOST/PORT/DB/USER/PWD")
		fmt.Println("详见 example/dbinit/db.go 顶部注释")
		os.Exit(1)
	}
	return DB
}
