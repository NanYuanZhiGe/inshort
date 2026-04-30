package dao

import (
	"database/sql"
)

type DAO interface {
	//要求单例实现
	createDatabase(pool *sql.DB)
	// GetPool 要求单例实现
	GetPool() *sql.DB
	Test()
}

var db SQLite

func GetInst() SQLite {
	return db
}
