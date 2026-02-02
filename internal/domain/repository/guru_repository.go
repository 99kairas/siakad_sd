package repository

import "siakad_sd/internal/domain/entity"

type GuruRepository interface {
	Create(guru *entity.Guru) error
	FindByID(id string) (*entity.Guru, error)
	FindByPegawaiID(pegawaiID string) (*entity.Guru, error)
	FindAll() ([]entity.Guru, error)
	FindWaliKelas() ([]entity.Guru, error)
	FindPembinaEkskul() ([]entity.Guru, error)
	Update(guru *entity.Guru) error
	Delete(id string) error
}
