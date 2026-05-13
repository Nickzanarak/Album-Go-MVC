package Controllers

import (
	"Album-Go/Config"
	"Album-Go/Models"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// List ข้อมูล Album ทั้งหมด
func GetAlbums(c *gin.Context) {
	searchString := c.Query("searchString")
	var albums []Models.Album

	query := Config.DB.Preload("Songs").Preload("File").Where("IsDelete = ?", 0)

	if searchString != "" {
		query = query.Where("LOWER(name) LIKE LOWER(?)", "%"+searchString+"%")
	}

	if err := query.Find(&albums).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, albums)
}

// ดึงข้อมูล Album ตาม ID
func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	var album Models.Album

	err := Config.DB.Preload("Songs").Preload("File").
		Where("Id = ? AND IsDelete = ?", id, 0).
		First(&album).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "ไม่พบข้อมูลอัลบั้ม"})
		return
	}

	c.JSON(http.StatusOK, album)
}

// Create
func CreateAlbum(c *gin.Context) {
	name := c.PostForm("Name")
	description := c.PostForm("Description")
	songNames := c.PostFormArray("SongName[]")
	fmt.Println("Songs received:", songNames)

	file, err := c.FormFile("File")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาเลือกรูปภาพสำหรับอัลบั้ม"})
		return
	}

	newId := uuid.New().String()
	savePath := "uploads/images/covers/" + newId + ".png"
	fmt.Println("Saving file to:", savePath)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		fmt.Println("Save error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ไม่สามารถบันทึกไฟล์ได้"})
		return
	}
	fmt.Println("File saved successfully")
	newFile := Models.File{
		Id:         newId,
		FileName:   file.Filename,
		FilePath:   "/images/covers/" + newId + ".png",
		CreateDate: time.Now(),
		UpdateDate: time.Now(),
		IsDelete:   false,
	}
	Config.DB.Create(&newFile)

	album := Models.Album{
		Name:        name,
		Description: description,
		FileId:      &newFile.Id,
		CreateBy:    "AdminNick",
		CreateDate:  time.Now(),
		UpdateDate:  time.Now(),
		IsDelete:    0,
	}

	for _, sName := range songNames {
		album.Songs = append(album.Songs, Models.Song{
			Name:       sName,
			CreateDate: time.Now(),
			UpdateDate: time.Now(),
			IsDelete:   0,
		})
	}

	if err := Config.DB.Create(&album).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": album.Id, "message": "บันทึกข้อมูลอัลบั้มสำเร็จ"})
}

// Edit
func UpdateAlbum(c *gin.Context) {
	id := c.Param("id")
	var albumInDb Models.Album

	// ดึงข้อมูลเดิมจาก DB มาดูก่อน
	if err := Config.DB.Preload("Songs").First(&albumInDb, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบข้อมูลอัลบั้ม"})
		return
	}

	//รับค่าจาก Form
	name := c.PostForm("Name")
	description := c.PostForm("Description")
	songNames := c.PostFormArray("SongNames[]")
	fmt.Println("Songs received in Update:", songNames)
	// จัดการเรื่องไฟล์ (ถ้ามีการเลือกไฟล์ใหม่)
	file, _ := c.FormFile("File")
	if file != nil {
		newId := uuid.New().String()
		filePath := "uploads/images/covers/" + newId + ".png"
		c.SaveUploadedFile(file, filePath)

		newFile := Models.File{
			Id:         newId,
			FileName:   file.Filename,
			FilePath:   "/images/covers/" + newId + ".png",
			CreateDate: time.Now(),
			UpdateDate: time.Now(),
			IsDelete:   false,
		}
		Config.DB.Create(&newFile)
		albumInDb.FileId = &newFile.Id
	}

	//อัปเดตข้อมูลทั่วไป
	albumInDb.Name = name
	albumInDb.Description = description
	albumInDb.UpdateBy = "AdminEdit"
	albumInDb.UpdateDate = time.Now()

	//จัดการเรื่องเพลง
	Config.DB.Where("AlbumId = ?", id).Delete(&Models.Song{})
	albumInDb.Songs = []Models.Song{}

	for _, sName := range songNames {
		albumInDb.Songs = append(albumInDb.Songs, Models.Song{
			Name:       sName,
			CreateDate: time.Now(),
			UpdateBy:   "AdminEdit",
			UpdateDate: time.Now(),
			IsDelete:   0,
		})
	}

	//บันทึกการเปลี่ยนแปลง
	Config.DB.Save(&albumInDb)

	c.JSON(http.StatusOK, gin.H{"message": "อัปเดตข้อมูลสำเร็จ"})
}

// delete
func DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	var album Models.Album

	if err := Config.DB.First(&album, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบข้อมูล"})
		return
	}
	album.IsDelete = 1
	album.UpdateBy = "AdminDelete"
	album.UpdateDate = time.Now()
	Config.DB.Save(&album)

	c.JSON(http.StatusOK, gin.H{"message": "ลบข้อมูลสำเร็จ"})
}
