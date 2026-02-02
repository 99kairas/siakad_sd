package repository

import "siakad_sd/internal/domain/entity"

type PegawaiRepository interface {
	Create(pegawai *entity.Pegawai) error
	FindByID(id string) (*entity.Pegawai, error)
	FindByNIP(nip string) (*entity.Pegawai, error)
	FindByNIK(nik string) (*entity.Pegawai, error)
	FindAll() ([]entity.Pegawai, error)
	Update(pegawai *entity.Pegawai) error
	Delete(id string) error
}
