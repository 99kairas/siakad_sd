package repository

import "siakad_sd/internal/domain/entity"

type MataPelajaranRepository interface {
	Create(mapel *entity.MataPelajaran) error
	FindByID(id string) (*entity.MataPelajaran, error)
	FindByKode(kode string) (*entity.MataPelajaran, error)
	FindAll() ([]entity.MataPelajaran, error)
	FindByTingkat(tingkat string) ([]entity.MataPelajaran, error)
	FindByKelompok(kelompok string) ([]entity.MataPelajaran, error)
	Update(mapel *entity.MataPelajaran) error
	Delete(id string) error
}
