package Models

import "time"

type Song struct {
	Id         int       `gorm:"primaryKey;column:Id" json:"id"`
	AlbumId    int       `gorm:"column:AlbumId" json:"albumId"`
	Name       string    `gorm:"column:Name" json:"name"`
	CreateBy   string    `gorm:"column:CreateBy" json:"createBy"`
	CreateDate time.Time `gorm:"column:CreateDate" json:"createDate"`
	UpdateBy   string    `gorm:"column:UpdateBy" json:"updateBy"`
	UpdateDate time.Time `gorm:"column:UpdateDate" json:"updateDate"`
	IsDelete   byte      `gorm:"column:IsDelete" json:"isDelete"`
}

func (b *Song) TableName() string {
	return "Song"
}
