package Models

import "time"

type Album struct {
	Id          int       `gorm:"primaryKey;column:id" json:"id"`
	Name        string    `gorm:"column:name" json:"name"`
	FileId      *string   `gorm:"column:FileId" json:"fileId"`
	Description string    `gorm:"column:Description" json:"description"`
	CreateBy    string    `gorm:"column:CreateBy" json:"createBy"`
	CreateDate  time.Time `gorm:"column:CreateDate" json:"createDate"`
	UpdateBy    string    `gorm:"column:UpdateBy" json:"updateBy"`
	UpdateDate  time.Time `gorm:"column:UpdateDate" json:"updateDate"`
	IsDelete    byte      `gorm:"column:IsDelete" json:"isDelete"`

	Songs []Song `gorm:"foreignKey:AlbumId" json:"songs"`
	File  File   `gorm:"foreignKey:Id;references:FileId" json:"file"`
}

func (b *Album) TableName() string {
	return "Album"
}
