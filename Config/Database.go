package Config

import (
	"fmt"
	"log"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

var DB *gorm.DB

type DBConfig struct {
	Host   string
	DBName string
}

func BuildDBConfig() *DBConfig {
	dbConfig := DBConfig{
		Host:   "localhost\\TEW_SQLEXPRESS",
		DBName: "Album",
	}
	return &dbConfig
}

func DbURL(dbConfig *DBConfig) string {
	return fmt.Sprintf("server=%s;database=%s;integratedSecurity=true",
		dbConfig.Host,
		dbConfig.DBName,
	)
}

func ConnectDatabase() {
	config := BuildDBConfig()
	dsn := DbURL(config)

	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("เชื่อมต่อแบบ Windows Auth ไม่สำเร็จ: ", err)
	}

	fmt.Println("Connect Database สำเร็จ (โดยไม่ใช้ Login)")
	DB = db
}
