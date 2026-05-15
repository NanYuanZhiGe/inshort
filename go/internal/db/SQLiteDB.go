package db

import (
	"com.nyzg.inshort/internal/config"
	"com.nyzg.inshort/internal/constant"
	"fmt"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
	"os"
	"runtime"
)

var mDb *sqlx.DB = nil

func Init(cfg *config.Config) error {
	db, err := sqlx.Connect("sqlite", "data/msg.db")
	if err != nil {
		fmt.Println("数据库创建失败", err)
		os.Exit(constant.DB_ERROR)
	}
	mDb = db
	if cfg != nil {
		db.SetMaxOpenConns(cfg.DB.MaxConn)
		db.SetMaxIdleConns(cfg.DB.MaxIdle)
	} else {
		db.SetMaxOpenConns(runtime.NumCPU() * 2)
		db.SetMaxIdleConns(max(runtime.NumCPU()>>1, 2))
	}
	_, err = db.Exec(`PRAGMA journal_mode=WAL;`)
	if err != nil {
		fmt.Println("无法把数据库切换为WAL模式", err)
		os.Exit(constant.DB_ERROR)
	}
	return nil
}

func GetDb() *sqlx.DB {
	return mDb
}

func CloseDB() {
	if mDb == nil {
		err := mDb.Close()
		if err != nil {
			fmt.Println("数据库关闭出现异常：", err)
		}
	}
}
