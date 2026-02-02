package entity

import "time"

type Prestasi struct {
	ID                string    `gorm:"primaryKey;not null"`
	KodePrestasi      string    `gorm:"null"`
	SiswaID           string    `gorm:"null"`
	GuruID            string    `gorm:"null"`
	JenisPrestasi     string    `gorm:"null"`
	Kategori          string    `gorm:"null"`
	NamaPrestasi      string    `gorm:"null"`
	NamaKegiatan      string    `gorm:"null"`
	Tingkat           string    `gorm:"null"`
	Peringkat         string    `gorm:"null"`
	Penyelenggara     string    `gorm:"null"`
	TempatKegiatan    string    `gorm:"null"`
	TanggalMulai      string    `gorm:"null"`
	TanggalSelesai    string    `gorm:"null"`
	PembimbingID      string    `gorm:"null"`
	PembimbingKeduaID string    `gorm:"null"`
	SertifikatUrl     string    `gorm:"null"`
	PiagamUrl         string    `gorm:"null"`
	FotoUrl           string    `gorm:"null"`
	Keterangan        string    `gorm:"null"`
	CreatedBy         string    `gorm:"null"`
	CreatedAt         time.Time `gorm:"null"`
	UpdatedAt         time.Time `gorm:"null"`
}

func (Prestasi) TableName() string {
	return "prestasi"
}
