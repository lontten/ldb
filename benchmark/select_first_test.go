package benchmark

import (
	"context"
	"testing"

	"github.com/lontten/ldb/v2"
	"gorm.io/gorm"
)

func setupTest_BenchmarkFirst(b *testing.B) {
	InsertUsers(seededUsers, b)

	b.Cleanup(func() {
		CleanUsers(b)
	})

}
func BenchmarkFirst_ldb(b *testing.B) {
	setupTest_BenchmarkFirst(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		user, err := ldb.First[User](DB, ldb.W().Eq("id", rowID(i)))
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
		if user == nil {
			b.Fatalf("select failed: id %d not found", rowID(i))
		}
	}

}

func BenchmarkFirst_gorm(b *testing.B) {
	setupTest_BenchmarkFirst(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var user User
		err := GDB.First(&user, rowID(i)).Error
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
	}

}

func BenchmarkFirst_gormT(b *testing.B) {
	ctx := context.Background()
	setupTest_BenchmarkFirst(b)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := gorm.G[User](GDB).Where("id = ?", rowID(i)).First(ctx)
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
	}

}

func BenchmarkFirst_xorm(b *testing.B) {
	setupTest_BenchmarkFirst(b)

	var user User

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		has, err := XDB.NoAutoCondition().ID(rowID(i)).Get(&user)
		if err != nil {
			b.Fatalf("select failed: %v", err)
		}
		if !has {
			b.Fatalf("select failed: id %d not found", rowID(i))
		}
	}

}
