package Repositories

import (
	"Album-Go/Domains"

	"gorm.io/gorm"
)

type AlbumRepository struct {
	db *gorm.DB
}

func NewAlbumRepository(db *gorm.DB) *AlbumRepository {
	return &AlbumRepository{db: db}
}

func (r *AlbumRepository) GetAll(searchString string) ([]Domains.Album, error) {
	var albums []Domains.Album
	query := r.db.Preload("Songs").Preload("File").Where("IsDelete = ?", 0)
	if searchString != "" {
		query = query.Where("LOWER(name) LIKE LOWER(?)", "%"+searchString+"%")
	}
	err := query.Find(&albums).Error
	return albums, err
}

func (r *AlbumRepository) GetByID(id string) (Domains.Album, error) {
	var album Domains.Album
	err := r.db.Preload("Songs").Preload("File").
		Where("Id = ? AND IsDelete = ?", id, 0).
		First(&album).Error
	return album, err
}

func (r *AlbumRepository) Create(album Domains.Album) error {
	return r.db.Create(&album).Error
}

func (r *AlbumRepository) CreateFile(file Domains.File) error {
	return r.db.Create(&file).Error
}

func (r *AlbumRepository) Update(album Domains.Album) error {
	return r.db.Save(&album).Error
}

func (r *AlbumRepository) DeleteSongs(albumId string) error {
	return r.db.Where("AlbumId = ?", albumId).Delete(&Domains.Song{}).Error
}

func (r *AlbumRepository) SoftDelete(id string) error {
	var album Domains.Album
	if err := r.db.First(&album, id).Error; err != nil {
		return err
	}
	album.IsDelete = 1
	album.UpdateBy = "AdminDelete"
	return r.db.Save(&album).Error
}
