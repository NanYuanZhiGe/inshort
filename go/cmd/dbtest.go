package main

import "com.nyzg.inshort/internal/db/dao"

func main() {
	db := dao.GetInst()
	db.Test()
}
