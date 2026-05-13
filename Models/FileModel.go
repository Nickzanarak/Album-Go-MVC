package Models

import "time"

type File struct {
	Id         string    `gorm:"primaryKey;column:Id" json:"id"`
	FileName   string    `gorm:"column:FileName" json:"fileName"`
	FilePath   string    `gorm:"column:FilePath" json:"filePath"`
	CreateBy   string    `gorm:"column:CreateBy" json:"createBy"`
	CreateDate time.Time `gorm:"column:CreateDate" json:"createDate"`
	UpdateBy   string    `gorm:"column:UpdateBy" json:"updateBy"`
	UpdateDate time.Time `gorm:"column:UpdateDate" json:"updateDate"`
	IsDelete   bool      `gorm:"column:IsDelete" json:"isDelete"`
}

func (b *File) TableName() string {
	return "File"
}
