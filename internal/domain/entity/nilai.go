package entity

import "time"

type Nilai struct {
	ID               string    `gorm:"primaryKey;not null"`
	SiswaID          string    `gorm:"null"`
	KelasID          string    `gorm:"null"`
	MataPelajaranID  string    `gorm:"null"`
	GuruID           string    `gorm:"null"`
	TahunAjaran      string    `gorm:"null"`
	Semester         string    `gorm:"null"`
	JenisNilai       string    `gorm:"null"`
	NamaPenilaian    string    `gorm:"null"`
	Nilai            float64   `gorm:"null"`
	NilaiMin         float64   `gorm:"null"`
	NilaiMax         float64   `gorm:"null"`
	Bobot            float64   `gorm:"null"`
	TanggalPenilaian string    `gorm:"null"`
	Keterangan       string    `gorm:"null"`
	InputBy          string    `gorm:"null"`
	CreatedAt        time.Time `gorm:"null"`
	UpdatedAt        time.Time `gorm:"null"`
}

func (Nilai) TableName() string {
	return "nilai"
}
