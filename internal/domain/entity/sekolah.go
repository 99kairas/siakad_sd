package entity

import "time"

type Sekolah struct {
	ID                 string    `gorm:"primaryKey;not null"`
	NPSN               string    `gorm:"unique"`
	NamaSekolah        string    `gorm:"null"`
	Alamat             string    `gorm:"null"`
	Kelurahan          string    `gorm:"null"`
	Kecamatan          string    `gorm:"null"`
	Kota               string    `gorm:"null"`
	Provinsi           string    `gorm:"null"`
	KodePos            string    `gorm:"null"`
	NoTelp             string    `gorm:"null"`
	NoFax              string    `gorm:"null"`
	Email              string    `gorm:"null"`
	Website            string    `gorm:"null"`
	StatusSekolah      string    `gorm:"null"`
	Akreditasi         string    `gorm:"null"`
	TanggalAkreditasi  string    `gorm:"null"`
	SkPendirian        string    `gorm:"null"`
	TanggalSkPendirian string    `gorm:"null"`
	NamaKepalaSekolah  string    `gorm:"null"`
	NipKepalaSekolah   string    `gorm:"null"`
	NamaYayasan        string    `gorm:"null"`
	NamaKetuaYayasan   string    `gorm:"null"`
	LogoUrl            string    `gorm:"null"`
	Visi               string    `gorm:"null"`
	Misi               string    `gorm:"null"`
	CreatedAt          time.Time `gorm:"null"`
	UpdatedAt          time.Time `gorm:"null"`
}

func (Sekolah) TableName() string {
	return "sekolah"
}
