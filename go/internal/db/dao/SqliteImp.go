package dao

import (
	"com.nyzg.inshort/internal/constant"
	"database/sql"
	"fmt"
	"github.com/bytedance/gopkg/util/logger"
	_ "github.com/glebarez/go-sqlite"
	"os"
	"runtime"
	"sync"
	"time"
)

type SQLite struct {
}

var dbLock sync.Once

func (s *SQLite) createDatabase(pool *sql.DB) {
	dbLock.Do(func() {
		dbs := []string{
			"testTb(id integer primary key autoincrement,name text default 'no name')",
		}
		for i := 0; i < len(dbs); i++ {
			_, err := pool.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s", dbs[i]))
			if err != nil {
				logger.Error(fmt.Sprintf("SQLite数据库测试创建数据库失败(%s)！", dbs[i]), err)
				os.Exit(constant.IO_ERROR)
			}
		}
	})
}

var (
	pool *sql.DB
	once sync.Once
)

func (s *SQLite) GetPool() *sql.DB {
	once.Do(func() {
		db, err := sql.Open("sqlite", "data/msg.db")
		if err != nil {
			logger.Error("SQLite创建数据库data.msg.db失败！", err)
			os.Exit(constant.IO_ERROR)
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(runtime.NumCPU() * 2)
		db.SetConnMaxIdleTime(90 * time.Second)
		db.SetConnMaxLifetime(60 * time.Second)

		_, err1 := db.Exec("PRAGMA journal_mode=WAL")
		_, err2 := db.Exec("PRAGMA busy_timeout=5000")
		_, err3 := db.Exec("PRAGMA synchronous=NORMAL")
		if err1 != nil || err2 != nil || err3 != nil {
			logger.Error("SQLite数据库无法进行一些设置！", err1, err2, err3)
			os.Exit(constant.IO_ERROR)
		}
		pool = db
		s.createDatabase(pool)
	})
	return pool
}

func (s *SQLite) Test() {
	p := s.GetPool()
	_, err := p.Exec("DELETE FROM testTb")
	if err != nil {
		logger.Error("SQLite数据库删除数据失败！", err)
		os.Exit(constant.IO_ERROR)
	}
	var nameArray = []string{"小红", "Amy", "小白"}
	for i := 0; i < len(nameArray); i++ {
		_, err := p.Exec(fmt.Sprintf("INSERT INTO testTb VALUES (null,'%s')", nameArray[i]))
		if err != nil {
			logger.Error("SQLite数据库测试插入数据失败！", err)
			os.Exit(constant.IO_ERROR)
		}
	}
	r, err := p.Query("SELECT * FROM testTb")
	if err != nil {
		logger.Error("SQLute数据库读取数据失败！", err)
		os.Exit(constant.IO_ERROR)
	}

	for r.Next() {
		var id int64
		var name string
		err = r.Scan(&id, &name)
		if err != nil {
			_ = r.Close()
			logger.Error("SQLute数据库迭代获取数据失败！", err)
			os.Exit(constant.IO_ERROR)
		}
		logger.Info(fmt.Sprintf("id: %d, name: %s", id, name))
	}
	_ = r.Close()
}
