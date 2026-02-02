package entity

import "time"

type Ekstrakurikuler struct {
	ID                   string    `gorm:"primaryKey;not null"`
	KodeEkskul           string    `gorm:"unique"`
	NamaEkskul           string    `gorm:"null"`
	Kategori             string    `gorm:"null"`
	PembinaID            string    `gorm:"null"`
	PembinaKeduaID       string    `gorm:"null"`
	JadwalHari           string    `gorm:"null"`
	JamMulai             string    `gorm:"null"`
	JamSelesai           string    `gorm:"null"`
	Tempat               string    `gorm:"null"`
	TingkatKelas         string    `gorm:"null"`
	KuotaMinimal         int       `gorm:"null"`
	KuotaMaksimal        int       `gorm:"null"`
	JumlahPesertaSaatIni int       `gorm:"null"`
	BiayaPerBulan        float64   `gorm:"null"`
	Deskripsi            string    `gorm:"null"`
	Tujuan               string    `gorm:"null"`
	IsWajib              bool      `gorm:"null"`
	IsActive             bool      `gorm:"null"`
	CreatedAt            time.Time `gorm:"null"`
	UpdatedAt            time.Time `gorm:"null"`
}

func (Ekstrakurikuler) TableName() string {
	return "ekstrakurikuler"
}
