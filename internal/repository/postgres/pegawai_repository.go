package postgres

import (
	"siakad_sd/internal/domain/entity"
	"siakad_sd/internal/domain/repository"

	"gorm.io/gorm"
)

type pegawaiRepository struct {
	db *gorm.DB
}

func NewPegawaiRepository(db *gorm.DB) repository.PegawaiRepository {
	return &pegawaiRepository{db: db}
}

func (r *pegawaiRepository) Create(pegawai *entity.Pegawai) error {
	return r.db.Create(pegawai).Error
}

func (r *pegawaiRepository) FindByID(id string) (*entity.Pegawai, error) {
	var pegawai entity.Pegawai
	err := r.db.First(&pegawai, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &pegawai, nil
}

func (r *pegawaiRepository) FindByNIP(nip string) (*entity.Pegawai, error) {
	var pegawai entity.Pegawai
	err := r.db.Where("nip = ?", nip).First(&pegawai).Error
	if err != nil {
		return nil, err
	}
	return &pegawai, nil
}

func (r *pegawaiRepository) FindByNIK(nik string) (*entity.Pegawai, error) {
	var pegawai entity.Pegawai
	err := r.db.Where("nik = ?", nik).First(&pegawai).Error
	if err != nil {
		return nil, err
	}
	return &pegawai, nil
}

func (r *pegawaiRepository) FindAll() ([]entity.Pegawai, error) {
	var pegawais []entity.Pegawai
	err := r.db.Find(&pegawais).Error
	return pegawais, err
}

func (r *pegawaiRepository) Update(pegawai *entity.Pegawai) error {
	return r.db.Save(pegawai).Error
}

func (r *pegawaiRepository) Delete(id string) error {
	return r.db.Delete(&entity.Pegawai{}, "id = ?", id).Error
}
