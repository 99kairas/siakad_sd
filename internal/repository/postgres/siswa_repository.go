package postgres

import (
	"siakad_sd/internal/domain/entity"
	"siakad_sd/internal/domain/repository"

	"gorm.io/gorm"
)

type siswaRepository struct {
	db *gorm.DB
}

func NewSiswaRepository(db *gorm.DB) repository.SiswaRepository {
	return &siswaRepository{db: db}
}

func (r *siswaRepository) Create(siswa *entity.Siswa) error {
	return r.db.Create(siswa).Error
}

func (r *siswaRepository) FindByID(id string) (*entity.Siswa, error) {
	var siswa entity.Siswa
	err := r.db.First(&siswa, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &siswa, nil
}

func (r *siswaRepository) FindByNISN(nisn string) (*entity.Siswa, error) {
	var siswa entity.Siswa
	err := r.db.Where("nisn = ?", nisn).First(&siswa).Error
	if err != nil {
		return nil, err
	}
	return &siswa, nil
}

func (r *siswaRepository) FindByNIS(nis string) (*entity.Siswa, error) {
	var siswa entity.Siswa
	err := r.db.Where("nis = ?", nis).First(&siswa).Error
	if err != nil {
		return nil, err
	}
	return &siswa, nil
}

func (r *siswaRepository) FindAll() ([]entity.Siswa, error) {
	var siswas []entity.Siswa
	err := r.db.Find(&siswas).Error
	return siswas, err
}

func (r *siswaRepository) FindByStatus(status string) ([]entity.Siswa, error) {
	var siswas []entity.Siswa
	err := r.db.Where("status_siswa = ?", status).Find(&siswas).Error
	return siswas, err
}

func (r *siswaRepository) Update(siswa *entity.Siswa) error {
	return r.db.Save(siswa).Error
}

func (r *siswaRepository) Delete(id string) error {
	return r.db.Delete(&entity.Siswa{}, "id = ?", id).Error
}
