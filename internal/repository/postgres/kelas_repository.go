package postgres

import (
	"siakad_sd/internal/domain/entity"
	"siakad_sd/internal/domain/repository"

	"gorm.io/gorm"
)

type kelasRepository struct {
	db *gorm.DB
}

func NewKelasRepository(db *gorm.DB) repository.KelasRepository {
	return &kelasRepository{db: db}
}

func (r *kelasRepository) Create(kelas *entity.Kelas) error {
	return r.db.Create(kelas).Error
}

func (r *kelasRepository) FindByID(id string) (*entity.Kelas, error) {
	var kelas entity.Kelas
	err := r.db.First(&kelas, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &kelas, nil
}

func (r *kelasRepository) FindByKode(kode string) (*entity.Kelas, error) {
	var kelas entity.Kelas
	err := r.db.Where("kode_kelas = ?", kode).First(&kelas).Error
	if err != nil {
		return nil, err
	}
	return &kelas, nil
}

func (r *kelasRepository) FindAll() ([]entity.Kelas, error) {
	var kelas []entity.Kelas
	err := r.db.Find(&kelas).Error
	return kelas, err
}

func (r *kelasRepository) FindByTahunAjaran(tahunAjaran string) ([]entity.Kelas, error) {
	var kelas []entity.Kelas
	err := r.db.Where("tahun_ajaran = ?", tahunAjaran).Find(&kelas).Error
	return kelas, err
}

func (r *kelasRepository) FindByTingkat(tingkat string) ([]entity.Kelas, error) {
	var kelas []entity.Kelas
	err := r.db.Where("tingkat = ?", tingkat).Find(&kelas).Error
	return kelas, err
}

func (r *kelasRepository) Update(kelas *entity.Kelas) error {
	return r.db.Save(kelas).Error
}

func (r *kelasRepository) Delete(id string) error {
	return r.db.Delete(&entity.Kelas{}, "id = ?", id).Error
}
