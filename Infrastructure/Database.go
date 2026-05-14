package Infrastructure

import (
	"fmt"
	"log"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "server=localhost\\TEW_SQLEXPRESS;database=Album;integratedSecurity=true"
	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("เชื่อมต่อฐานข้อมูลไม่สำเร็จ: ", err)
	}
	fmt.Println("Connect Database สำเร็จ (โดยไม่ใช้ Login)")
	DB = db
}
