package db

import (
	"fmt"
	"github.com/dgraph-io/badger/v4"
)

var mDb *badger.DB = nil

func Init() error {
	//数据库的文件保存在/data下面
	db, err := badger.Open(badger.DefaultOptions("/data").WithInMemory(false))
	if err != nil {
		return err
	}
	mDb = db
	return nil
}

func CloseDB() {
	if mDb != nil {
		err := mDb.Close()
		if err != nil {
			fmt.Println("数据库关闭出错：", err)
		}
		fmt.Println("数据库正常关闭")
	}
}
