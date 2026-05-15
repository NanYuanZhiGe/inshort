package main

import (
	"com.nyzg.inshort/internal/constant"
	"com.nyzg.inshort/internal/db"
	"fmt"
	"os"
)

type TestPO struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
}

func main() {
	fmt.Println("测试SQLite数据库的读写功能")
	err := db.Init(nil)
	if err != nil {
		fmt.Println("无法打开数据库")
		os.Exit(constant.DB_ERROR)
	}
	defer db.CloseDB()
	conn := db.GetDb()
	_, err = conn.Exec(`CREATE TABLE IF NOT EXISTS testTb (id integer primary key autoincrement,name text)`)
	if err != nil {
		fmt.Println("无法创建数据库表", err)
		os.Exit(constant.DB_ERROR)
	}
	_, err = conn.Exec("INSERT INTO testTb VALUES (null,'1')")
	if err != nil {
		os.Exit(constant.DB_ERROR)
	}
	res, err := conn.Queryx("SELECT * FROM testTb")
	if err != nil {
		os.Exit(constant.DB_ERROR)
	}
	for res.Next() {
		var t TestPO
		err := res.StructScan(&t)
		if err != nil {
			fmt.Println("扫描结果集出现错误", err)
			continue
		}
		fmt.Println(t.ID, " ", t.Name)
	}
}
