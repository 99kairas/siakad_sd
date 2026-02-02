package entity

import "time"

type EkstrakurikulerSiswa struct {
	ID                string    `gorm:"primaryKey;not null"`
	EkstrakurikulerID string    `gorm:"null"`
	SiswaID           string    `gorm:"null"`
	TahunAjaran       string    `gorm:"null"`
	TanggalDaftar     string    `gorm:"null"`
	TanggalKeluar     string    `gorm:"null"`
	Status            string    `gorm:"null"`
	AlasanKeluar      string    `gorm:"null"`
	NilaiAkhir        float64   `gorm:"null"`
	Keterangan        string    `gorm:"null"`
	CreatedAt         time.Time `gorm:"null"`
	UpdatedAt         time.Time `gorm:"null"`
}

func (EkstrakurikulerSiswa) TableName() string {
	return "ekstrakurikuler_siswa"
}
