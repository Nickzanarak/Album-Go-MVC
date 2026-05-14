package Domains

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
	Songs       []Song    `gorm:"foreignKey:AlbumId" json:"songs"`
	File        File      `gorm:"foreignKey:Id;references:FileId" json:"file"`
}

func (b *Album) TableName() string { return "Album" }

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

func (b *File) TableName() string { return "File" }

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

func (b *Song) TableName() string { return "Song" }
