package benchmark

import (
	"testing"
	"time"

	"github.com/lontten/lcore/v2/types"
	"github.com/lontten/ldb/v2"
	"github.com/shopspring/decimal"
)

type User struct {
	Id        int64
	Name      string
	Age       int32
	Money     *decimal.Decimal
	Day1      *time.Time
	Day2      types.LocalDateTime
	CreatedAt types.LocalDateTime
}

func (User) TableConf() *ldb.TableConfContext {
	return ldb.TableConf("users").
		PrimaryKeys("id").
		FillBackAfterInsert("id")
}

func (User) TableName() string {
	return "users"
}

type UserZero struct {
	Id        int64
	Name      string
	Age       int32
	Money     decimal.Decimal
	Day1      time.Time
	Day2      time.Time
	CreatedAt time.Time
}

func (UserZero) TableConf() *ldb.TableConfContext {
	return ldb.TableConf("users").
		PrimaryKeys("id").
		FillBackAfterInsert("id")
}

func (UserZero) TableName() string {
	return "users"
}

const (
	seededUsers = 50000
	listRows    = 5000
	listLimit   = 20
	listAge     = 12
)

// rowID 把循环下标映射到预置行 id，范围 1..seededUsers。
func rowID(i int) int64 {
	return int64(i%seededUsers) + 1
}

type UserProfile struct {
	UserId int64  `gorm:"column:user_id;primaryKey" xorm:"'user_id' pk"`
	City   string `gorm:"column:city" xorm:"'city'"`
}

func (UserProfile) TableName() string { return "user_profiles" }

func (UserProfile) TableConf() *ldb.TableConfContext {
	return ldb.TableConf("user_profiles").PrimaryKeys("user_id")
}

type UserCity struct {
	Id   int64  `gorm:"column:id"`
	Name string `gorm:"column:name"`
	City string `gorm:"column:city"`
}

func InsertUsers(count int, b *testing.B) {
	if count <= 0 {
		return // 无需插入
	}

	const batchSize = 1000 // 固定每批插入 1000 条
	totalBatches := (count + batchSize - 1) / batchSize

	for batch := 0; batch < totalBatches; batch++ {
		start := batch * batchSize
		end := start + batchSize
		if end > count {
			end = count
		}

		users := make([]User, 0, end-start)
		for i := start; i < end; i++ {
			users = append(users, User{
				Id:   int64(i + 1), // ID从1开始
				Name: "tom",
				Age:  12,
			})
		}

		if err := GDB.Create(&users).Error; err != nil {
			b.Fatalf("batch insert failed (batch %d): %v", batch, err)
		}
	}
}

func InsertUsersZero(count int, b *testing.B) {
	if count <= 0 {
		return // 无需插入
	}

	const batchSize = 1000 // 固定每批插入 1000 条
	totalBatches := (count + batchSize - 1) / batchSize

	for batch := 0; batch < totalBatches; batch++ {
		start := batch * batchSize
		end := start + batchSize
		if end > count {
			end = count
		}

		users := make([]UserZero, 0, end-start)
		for i := start; i < end; i++ {
			users = append(users, UserZero{
				Id:   int64(i + 1), // ID从1开始
				Name: "tom",
				Age:  12,
			})
		}

		if err := GDB.Create(&users).Error; err != nil {
			b.Fatalf("batch insert failed (batch %d): %v", batch, err)
		}
	}
}
func InsertProfiles(count int, b *testing.B) {
	if count <= 0 {
		return
	}
	const batchSize = 1000
	for start := 0; start < count; start += batchSize {
		end := start + batchSize
		if end > count {
			end = count
		}
		rows := make([]UserProfile, 0, end-start)
		for i := start; i < end; i++ {
			rows = append(rows, UserProfile{UserId: int64(i + 1), City: "hz"})
		}
		if err := GDB.Create(&rows).Error; err != nil {
			b.Fatalf("batch profile insert failed: %v", err)
		}
	}
}

func CleanUsers(b *testing.B) {
	_, err := ldb.Exec(DB, "TRUNCATE TABLE user_profiles, users")
	if err != nil {
		b.Fatalf("清理数据失败: %v", err)
	}
}
