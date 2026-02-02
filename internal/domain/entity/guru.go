package entity

import "time"

type Guru struct {
	ID                 string    `gorm:"primaryKey;not null"`
	PegawaiID          string    `gorm:"null;unique"`
	StatusSertifikasi  string    `gorm:"null"`
	NoSertifikat       string    `gorm:"null"`
	TahunSertifikasi   string    `gorm:"null"`
	MataPelajaranUtama string    `gorm:"null"`
	IsWaliKelas        bool      `gorm:"null"`
	IsPembinaEkskul    bool      `gorm:"null"`
	CreatedAt          time.Time `gorm:"null"`
	UpdatedAt          time.Time `gorm:"null"`
	CreatedBy          string    `gorm:"null"`
}

func (Guru) TableName() string {
	return "guru"
}
