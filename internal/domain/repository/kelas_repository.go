package repository

import "siakad_sd/internal/domain/entity"

type KelasRepository interface {
	Create(kelas *entity.Kelas) error
	FindByID(id string) (*entity.Kelas, error)
	FindByKode(kode string) (*entity.Kelas, error)
	FindAll() ([]entity.Kelas, error)
	FindByTahunAjaran(tahunAjaran string) ([]entity.Kelas, error)
	FindByTingkat(tingkat string) ([]entity.Kelas, error)
	Update(kelas *entity.Kelas) error
	Delete(id string) error
}
