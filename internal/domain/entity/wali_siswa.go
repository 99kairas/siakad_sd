package entity

import "time"

type WaliSiswa struct {
	ID                        string    `gorm:"primaryKey;not null"`
	WaliID                    string    `gorm:"null"`
	SiswaID                   string    `gorm:"null"`
	Hubungan                  string    `gorm:"null"`
	StatusWali                string    `gorm:"null"`
	IsTinggalSerumah          bool      `gorm:"null"`
	IsPenanggungJawabKeuangan bool      `gorm:"null"`
	CreatedAt                 time.Time `gorm:"null"`
	UpdatedAt                 time.Time `gorm:"null"`
}

func (WaliSiswa) TableName() string {
	return "wali_siswa"
}
