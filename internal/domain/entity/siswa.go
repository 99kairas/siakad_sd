package entity

import "time"

type Siswa struct {
	ID                    string    `gorm:"primaryKey;not null"`
	UserID                string    `gorm:"null"`
	NISN                  string    `gorm:"null;unique"`
	NIS                   string    `gorm:"null;unique"`
	NamaLengkap           string    `gorm:"null"`
	JenisKelamin          string    `gorm:"null"`
	TempatLahir           string    `gorm:"null"`
	TanggalLahir          string    `gorm:"null"`
	Agama                 string    `gorm:"null"`
	Kewarganegaraan       string    `gorm:"null"`
	AnakKe                int       `gorm:"null"`
	JumlahSaudara         int       `gorm:"null"`
	Alamat                string    `gorm:"null"`
	RtRw                  string    `gorm:"null"`
	Kelurahan             string    `gorm:"null"`
	Kecamatan             string    `gorm:"null"`
	Kota                  string    `gorm:"null"`
	Provinsi              string    `gorm:"null"`
	KodePos               string    `gorm:"null"`
	JarakRumahKeSekolahKm float64   `gorm:"null"`
	WaktuTempuhMenit      int       `gorm:"null"`
	NoTelpRumah           string    `gorm:"null"`
	Transportasi          string    `gorm:"null"`
	TinggiBadan           int       `gorm:"null"`
	BeratBadan            int       `gorm:"null"`
	GolonganDarah         string    `gorm:"null"`
	RiwayatPenyakit       string    `gorm:"null"`
	FotoUrl               string    `gorm:"null"`
	TanggalMasuk          string    `gorm:"null"`
	AsalSekolah           string    `gorm:"null"`
	StatusSiswa           string    `gorm:"null"`
	TanggalKeluar         string    `gorm:"null"`
	AlasanKeluar          string    `gorm:"null"`
	CreatedAt             time.Time `gorm:"null"`
	UpdatedAt             time.Time `gorm:"null"`
	CreatedBy             string    `gorm:"null"`
}

func (Siswa) TableName() string {
	return "siswa"
}
