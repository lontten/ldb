package benchmark

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"
	"github.com/lontten/ldb/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"xorm.io/xorm"
)

var DB ldb.Engine
var GDB *gorm.DB
var XDB *xorm.Engine

func init() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		panic("DATABASE_URL is required")
	}

	conf, err := pgConfFromURL(dsn)
	if err != nil {
		panic(fmt.Sprintf("parse DATABASE_URL: %v", err))
	}
	db, err := ldb.Connect(conf, &ldb.PoolConf{
		MaxIdleCount: 10,               // 设置最大空闲连接数
		MaxOpen:      20,               // 设置最大打开连接数
		MaxLifetime:  30 * time.Minute, // 设置连接的最大生存期
		MaxIdleTime:  10 * time.Minute, // 设置连接的最大空闲时间
	})
	if err != nil {
		panic(fmt.Sprintf("init ldb: %v", err))
	}
	DB = db

	// 单条写入不包默认事务，与 ldb / xorm 的单语句写入对齐。
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                 logger.Default.LogMode(logger.Silent),
		SkipDefaultTransaction: true,
	})
	if err != nil {
		panic(fmt.Sprintf("init gorm: %v", err))
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		panic(fmt.Sprintf("init gorm: %v", err))
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)
	GDB = gdb

	engine, err := xorm.NewEngine("postgres", dsn)
	if err != nil {
		panic(fmt.Sprintf("init xorm: %v", err))
	}
	if err := engine.Ping(); err != nil {
		panic(fmt.Sprintf("init xorm: %v", err))
	}
	engine.SetMaxOpenConns(20)
	engine.SetMaxIdleConns(10)
	engine.SetConnMaxLifetime(30 * time.Minute)
	engine.SetConnMaxIdleTime(10 * time.Minute)
	XDB = engine
}

// pgConfFromURL 把 DATABASE_URL 转成 ldb.PgConf。
// 查询参数原样放进 Other，避免 ldb 在 Other 为空时自行加上 TimeZone。
func pgConfFromURL(dsn string) (ldb.PgConf, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return ldb.PgConf{}, err
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return ldb.PgConf{}, fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	password, _ := u.User.Password()
	port := u.Port()
	if port == "" {
		port = "5432"
	}
	other := strings.ReplaceAll(u.RawQuery, "&", " ")
	if other == "" {
		other = "sslmode=disable"
	}
	return ldb.PgConf{
		Host:     u.Hostname(),
		Port:     port,
		DbName:   strings.TrimPrefix(u.Path, "/"),
		User:     u.User.Username(),
		Password: password,
		Other:    other,
	}, nil
}
