package entity

import "time"

type RaporNilai struct {
	ID                    string    `gorm:"primaryKey;not null"`
	RaporID               string    `gorm:"null"`
	MataPelajaranID       string    `gorm:"null"`
	NilaiPengetahuan      float64   `gorm:"null"`
	PredikatPengetahuan   string    `gorm:"null"`
	NilaiKeterampilan     float64   `gorm:"null"`
	PredikatKeterampilan  string    `gorm:"null"`
	DeskripsiPengetahuan  string    `gorm:"null"`
	DeskripsiKeterampilan string    `gorm:"null"`
	CreatedAt             time.Time `gorm:"null"`
	UpdatedAt             time.Time `gorm:"null"`
}

func (RaporNilai) TableName() string {
	return "rapor_nilai"
}
