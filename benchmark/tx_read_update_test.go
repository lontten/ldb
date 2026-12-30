package benchmark

import (
	"context"
	"testing"

	"github.com/lontten/ldb/v2"
	"gorm.io/gorm"
)

func setupTest_BenchmarkTxReadUpdate(b *testing.B) {
	InsertUsers(seededUsers, b)

	b.Cleanup(func() {
		CleanUsers(b)
	})
}

func BenchmarkTxReadUpdate_ldb(b *testing.B) {
	setupTest_BenchmarkTxReadUpdate(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		id := rowID(i)
		tx, err := DB.Begin()
		if err != nil {
			b.Fatalf("begin failed: %v", err)
		}
		user, err := ldb.First[User](tx, ldb.W().Eq("id", id))
		if err != nil || user == nil {
			_ = tx.Rollback()
			b.Fatalf("select failed: %v", err)
		}
		if _, err := ldb.Update(tx, User{Age: 14}, ldb.W().Eq("id", id)); err != nil {
			_ = tx.Rollback()
			b.Fatalf("update failed: %v", err)
		}
		if err := tx.Commit(); err != nil {
			b.Fatalf("commit failed: %v", err)
		}
	}
}

func BenchmarkTxReadUpdate_gorm(b *testing.B) {
	setupTest_BenchmarkTxReadUpdate(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		id := rowID(i)
		tx := GDB.Begin()
		if tx.Error != nil {
			b.Fatalf("begin failed: %v", tx.Error)
		}
		var user User
		if err := tx.First(&user, id).Error; err != nil {
			_ = tx.Rollback()
			b.Fatalf("select failed: %v", err)
		}
		if err := tx.Model(&User{}).Where("id = ?", id).Updates(User{Age: 14}).Error; err != nil {
			_ = tx.Rollback()
			b.Fatalf("update failed: %v", err)
		}
		if err := tx.Commit().Error; err != nil {
			b.Fatalf("commit failed: %v", err)
		}
	}
}

func BenchmarkTxReadUpdate_gormT(b *testing.B) {
	ctx := context.Background()
	setupTest_BenchmarkTxReadUpdate(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		id := rowID(i)
		tx := GDB.Begin()
		if tx.Error != nil {
			b.Fatalf("begin failed: %v", tx.Error)
		}
		if _, err := gorm.G[User](tx).Where("id = ?", id).First(ctx); err != nil {
			_ = tx.Rollback()
			b.Fatalf("select failed: %v", err)
		}
		if _, err := gorm.G[User](tx).Where("id = ?", id).Updates(ctx, User{Age: 14}); err != nil {
			_ = tx.Rollback()
			b.Fatalf("update failed: %v", err)
		}
		if err := tx.Commit().Error; err != nil {
			b.Fatalf("commit failed: %v", err)
		}
	}
}

func BenchmarkTxReadUpdate_xorm(b *testing.B) {
	setupTest_BenchmarkTxReadUpdate(b)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		id := rowID(i)
		session := XDB.NewSession()
		if err := session.Begin(); err != nil {
			_ = session.Close()
			b.Fatalf("begin failed: %v", err)
		}
		var user User
		has, err := session.NoAutoCondition().ID(id).Get(&user)
		if err != nil || !has {
			_ = session.Rollback()
			_ = session.Close()
			b.Fatalf("select failed: %v", err)
		}
		if _, err := session.ID(id).Update(User{Age: 14}); err != nil {
			_ = session.Rollback()
			_ = session.Close()
			b.Fatalf("update failed: %v", err)
		}
		if err := session.Commit(); err != nil {
			_ = session.Close()
			b.Fatalf("commit failed: %v", err)
		}
		_ = session.Close()
	}
}
