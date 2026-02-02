package entity

import "time"

type Sarana struct {
	ID             string    `gorm:"primaryKey;not null"`
	KodeSarana     string    `gorm:"unique"`
	NamaSarana     string    `gorm:"null"`
	Kategori       string    `gorm:"null"`
	Jumlah         int       `gorm:"null"`
	LuasM2         float64   `gorm:"null"`
	Kondisi        string    `gorm:"null"`
	TahunPengadaan string    `gorm:"null"`
	SumberDana     string    `gorm:"null"`
	Keterangan     string    `gorm:"null"`
	Lokasi         string    `gorm:"null"`
	FotoUrl        string    `gorm:"null"`
	CreatedAt      time.Time `gorm:"null"`
	UpdatedAt      time.Time `gorm:"null"`
}

func (Sarana) TableName() string {
	return "sarana"
}
