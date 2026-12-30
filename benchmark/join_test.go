package benchmark

import (
	"context"
	"testing"

	"github.com/lontten/ldb/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupTest_BenchmarkJoin(b *testing.B) {
	InsertUsers(listRows, b)
	InsertProfiles(listRows, b)

	b.Cleanup(func() {
		CleanUsers(b)
	})
}

func BenchmarkJoin_ldb(b *testing.B) {
	setupTest_BenchmarkJoin(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rows, err := ldb.QueryBuild[UserCity](DB).
			Select("users.id").
			Select("users.name").
			Select("user_profiles.city").
			From("users").
			Join("user_profiles ON user_profiles.user_id = users.id").
			BoolWhere(true, "users.age = ?", listAge).
			OrderBy("users.id").
			Limit(listLimit).
			List()
		if err != nil {
			b.Fatalf("join failed: %v", err)
		}
		if len(rows) != listLimit {
			b.Fatalf("join failed: got %d rows", len(rows))
		}
	}
}

func BenchmarkJoin_gorm(b *testing.B) {
	setupTest_BenchmarkJoin(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var rows []UserCity
		err := GDB.Table("users").
			Select("users.id, users.name, user_profiles.city").
			Joins("JOIN user_profiles ON user_profiles.user_id = users.id").
			Where("users.age = ?", listAge).
			Order("users.id ASC").
			Limit(listLimit).
			Find(&rows).Error
		if err != nil {
			b.Fatalf("join failed: %v", err)
		}
		if len(rows) != listLimit {
			b.Fatalf("join failed: got %d rows", len(rows))
		}
	}
}

func BenchmarkJoin_gormT(b *testing.B) {
	ctx := context.Background()
	setupTest_BenchmarkJoin(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rows, err := gorm.G[UserCity](GDB).
			Table("users").
			Select("users.id, users.name, user_profiles.city").
			Joins(clause.InnerJoin.Association("user_profiles"), func(db gorm.JoinBuilder, joinTable clause.Table, curTable clause.Table) error {
				db.Where("user_profiles.user_id = users.id")
				return nil
			}).
			Where("users.age = ?", listAge).
			Order("users.id ASC").
			Limit(listLimit).
			Find(ctx)
		if err != nil {
			b.Fatalf("join failed: %v", err)
		}
		if len(rows) != listLimit {
			b.Fatalf("join failed: got %d rows", len(rows))
		}
	}
}

func BenchmarkJoin_xorm(b *testing.B) {
	setupTest_BenchmarkJoin(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var rows []UserCity
		err := XDB.Table("users").
			Select("users.id, users.name, user_profiles.city").
			Join("INNER", "user_profiles", "user_profiles.user_id = users.id").
			Where("users.age = ?", listAge).
			OrderBy("users.id ASC").
			Limit(listLimit).
			Find(&rows)
		if err != nil {
			b.Fatalf("join failed: %v", err)
		}
		if len(rows) != listLimit {
			b.Fatalf("join failed: got %d rows", len(rows))
		}
	}
}
