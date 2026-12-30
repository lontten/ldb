package hook

import (
	"github.com/jackc/pgtype"
	"github.com/lontten/lcore/v2/types"
)

/*
*
 */
func StringEn(v string) any {

	return v[1:]
}

type Hello struct {
	Name string `db:"hook.after:StringEn" json:"name"`
}

func ToArr(src pgtype.DateArray) []types.LocalDate {
	var arr []types.LocalDate
	err := src.AssignTo(&arr)
	if err != nil {
		panic(err)
	}
	return arr
}

func ToPgDateArr(src []types.LocalDate) pgtype.DateArray {
	var arr pgtype.DateArray
	err := arr.Set(src)
	if err != nil {
		panic(err)
	}
	return arr
}
