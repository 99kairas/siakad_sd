package repository

import "siakad_sd/internal/domain/entity"

type SiswaRepository interface {
	Create(siswa *entity.Siswa) error
	FindByID(id string) (*entity.Siswa, error)
	FindByNISN(nisn string) (*entity.Siswa, error)
	FindByNIS(nis string) (*entity.Siswa, error)
	FindAll() ([]entity.Siswa, error)
	FindByStatus(status string) ([]entity.Siswa, error)
	Update(siswa *entity.Siswa) error
	Delete(id string) error
}
