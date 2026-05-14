package Usecases

import (
	"Album-Go/Domains"
	"Album-Go/Infrastructure/Repositories"
	"time"
)

type AlbumUsecase struct {
	repo *Repositories.AlbumRepository
}

func NewAlbumUsecase(repo *Repositories.AlbumRepository) *AlbumUsecase {
	return &AlbumUsecase{repo: repo}
}

func (u *AlbumUsecase) GetAll(searchString string) ([]Domains.Album, error) {
	return u.repo.GetAll(searchString)
}

func (u *AlbumUsecase) GetByID(id string) (Domains.Album, error) {
	return u.repo.GetByID(id)
}

func (u *AlbumUsecase) Create(name, description string, songNames []string, fileName, newId string) error {

	newFile := Domains.File{
		Id:         newId,
		FileName:   fileName,
		FilePath:   "/images/covers/" + newId + ".png",
		CreateDate: time.Now(),
		UpdateDate: time.Now(),
		IsDelete:   false,
	}
	if err := u.repo.CreateFile(newFile); err != nil {
		return err
	}

	album := Domains.Album{
		Name:        name,
		Description: description,
		FileId:      &newFile.Id,
		CreateBy:    "AdminNick",
		CreateDate:  time.Now(),
		UpdateDate:  time.Now(),
		IsDelete:    0,
	}
	for _, sName := range songNames {
		album.Songs = append(album.Songs, Domains.Song{
			Name:       sName,
			CreateDate: time.Now(),
			UpdateDate: time.Now(),
			IsDelete:   0,
		})
	}
	return u.repo.Create(album)
}

func (u *AlbumUsecase) Update(id, name, description string, songNames []string, fileName string, newFileId string, hasNewFile bool) error {
	album, err := u.repo.GetByID(id)
	if err != nil {
		return err
	}

	if hasNewFile {
		newFile := Domains.File{
			Id:         newFileId,
			FileName:   fileName,
			FilePath:   "/images/covers/" + newFileId + ".png",
			CreateDate: time.Now(),
			UpdateDate: time.Now(),
			IsDelete:   false,
		}
		u.repo.CreateFile(newFile)
		album.FileId = &newFile.Id
	}

	album.Name = name
	album.Description = description
	album.UpdateBy = "AdminEdit"
	album.UpdateDate = time.Now()

	u.repo.DeleteSongs(id)
	album.Songs = []Domains.Song{}
	for _, sName := range songNames {
		album.Songs = append(album.Songs, Domains.Song{
			Name:       sName,
			CreateDate: time.Now(),
			UpdateBy:   "AdminEdit",
			UpdateDate: time.Now(),
			IsDelete:   0,
		})
	}
	return u.repo.Update(album)
}

func (u *AlbumUsecase) Delete(id string) error {
	return u.repo.SoftDelete(id)
}
