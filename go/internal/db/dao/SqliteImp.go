package dao

import (
	"com.nyzg.inshort/internal/constant"
	"fmt"
	"github.com/bytedance/gopkg/util/logger"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"os"
	"runtime"
	"sync"
	"time"
)

type SQLite struct {
}

type TestPO struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Name string `gorm:"default:no name"`
}

func (TestPO) TableName() string {
	return "testTb"
}

var (
	gormDB     *gorm.DB
	once       sync.Once
	createOnce sync.Once
)

func (s *SQLite) createDatabase() {
	createOnce.Do(func() {
		// ORM 自动建表！！！
		err := gormDB.AutoMigrate(&TestPO{})
		if err != nil {
			logger.Error("SQLite 自动建表失败！", err)
			os.Exit(constant.IO_ERROR)
		}
	})
}

func (s *SQLite) GetPool() *gorm.DB {
	once.Do(func() {
		// 打开 SQLite
		db, err := gorm.Open(sqlite.Open("data/msg.db"), &gorm.Config{})
		if err != nil {
			logger.Error("SQLite 创建数据库失败！", err)
			os.Exit(constant.IO_ERROR)
		}

		sqlDB, err := db.DB()
		if err != nil {
			logger.Error("获取底层连接失败", err)
			os.Exit(constant.IO_ERROR)
		}

		sqlDB.SetMaxOpenConns(1)
		sqlDB.SetMaxIdleConns(runtime.NumCPU() * 2)
		sqlDB.SetConnMaxIdleTime(90 * time.Second)
		sqlDB.SetConnMaxLifetime(60 * time.Second)

		db.Exec("PRAGMA journal_mode=WAL")
		db.Exec("PRAGMA busy_timeout=5000")
		db.Exec("PRAGMA synchronous=NORMAL")

		gormDB = db
		s.createDatabase()
	})

	return gormDB
}

func (s *SQLite) Test() {
	db := s.GetPool()

	db.Exec("DELETE FROM testTb")

	nameArray := []string{"小红", "Amy", "小白"}
	for _, name := range nameArray {
		err := db.Create(&TestPO{Name: name}).Error
		if err != nil {
			logger.Error("插入数据失败", err)
			os.Exit(constant.IO_ERROR)
		}
	}

	var list []TestPO
	db.Find(&list)

	for _, v := range list {
		logger.Info(fmt.Sprintf("id: %d, name: %s", v.ID, v.Name))
	}
}
