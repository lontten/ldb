module example

go 1.25.0

replace github.com/lontten/ldb/v2 => ../

require github.com/lontten/ldb/v2 v2.24.2

require (
	github.com/go-sql-driver/mysql v1.10.0
	github.com/lontten/lcore/v2 v2.23.1
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/gofrs/uuid v4.4.0+incompatible // indirect
	github.com/jackc/pgx/v5 v5.10.0 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/lontten/lutil v0.3.0 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/shopspring/decimal v1.4.0 // indirect
	golang.org/x/exp v0.0.0-20260611194520-c48552f49976 // indirect
	golang.org/x/text v0.38.0 // indirect
	gorm.io/gorm v1.31.1 // indirect
	gorm.io/plugin/soft_delete v1.2.1 // indirect
)
