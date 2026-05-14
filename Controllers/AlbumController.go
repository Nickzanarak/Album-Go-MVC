package Controllers

import (
	"Album-Go/Usecases"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AlbumController struct {
	usecase *Usecases.AlbumUsecase
}

func NewAlbumController(usecase *Usecases.AlbumUsecase) *AlbumController {
	return &AlbumController{usecase: usecase}
}

func (ctrl *AlbumController) GetAlbums(c *gin.Context) {
	searchString := c.Query("searchString")
	albums, err := ctrl.usecase.GetAll(searchString)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, albums)
}

func (ctrl *AlbumController) GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	album, err := ctrl.usecase.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "ไม่พบข้อมูลอัลบั้ม"})
		return
	}
	c.JSON(http.StatusOK, album)
}

func (ctrl *AlbumController) CreateAlbum(c *gin.Context) {
	name := c.PostForm("Name")
	description := c.PostForm("Description")
	songNames := c.PostFormArray("SongName[]")

	file, err := c.FormFile("File")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาเลือกรูปภาพสำหรับอัลบั้ม"})
		return
	}

	newId := uuid.New().String()
	savePath := "uploads/images/covers/" + newId + ".png"
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ไม่สามารถบันทึกไฟล์ได้"})
		return
	}

	if err := ctrl.usecase.Create(name, description, songNames, file.Filename, newId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "บันทึกข้อมูลอัลบั้มสำเร็จ"})
}

func (ctrl *AlbumController) UpdateAlbum(c *gin.Context) {
	id := c.Param("id")
	name := c.PostForm("Name")
	description := c.PostForm("Description")
	songNames := c.PostFormArray("SongNames[]")

	file, _ := c.FormFile("File")
	hasNewFile := file != nil
	fileName := ""
	newFileId := ""

	if hasNewFile {
		newId := uuid.New().String()
		savePath := "uploads/images/covers/" + newId + ".png"
		c.SaveUploadedFile(file, savePath)
		fileName = file.Filename
		newFileId = newId
	}

	if err := ctrl.usecase.Update(id, name, description, songNames, fileName, newFileId, hasNewFile); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "อัปเดตข้อมูลสำเร็จ"})
}

func (ctrl *AlbumController) DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	if err := ctrl.usecase.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ไม่พบข้อมูล"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ลบข้อมูลสำเร็จ"})
}
