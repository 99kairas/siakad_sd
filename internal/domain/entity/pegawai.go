package entity

import "time"

type Pegawai struct {
	ID                 string    `gorm:"primaryKey;not null"`
	UserID             string    `gorm:"null"`
	NIP                string    `gorm:"null;unique"`
	NIK                string    `gorm:"null;unique"`
	NamaLengkap        string    `gorm:"null"`
	GelarDepan         string    `gorm:"null"`
	GelarBelakang      string    `gorm:"null"`
	JenisKelamin       string    `gorm:"null"`
	TempatLahir        string    `gorm:"null"`
	TanggalLahir       string    `gorm:"null"`
	Agama              string    `gorm:"null"`
	StatusPerkawinan   string    `gorm:"null"`
	Alamat             string    `gorm:"null"`
	RtRw               string    `gorm:"null"`
	Kelurahan          string    `gorm:"null"`
	Kecamatan          string    `gorm:"null"`
	Kota               string    `gorm:"null"`
	Provinsi           string    `gorm:"null"`
	KodePos            string    `gorm:"null"`
	NoTelp             string    `gorm:"null"`
	NoHp               string    `gorm:"null"`
	Email              string    `gorm:"null"`
	FotoUrl            string    `gorm:"null"`
	JenisPtk           string    `gorm:"null"`
	StatusKepegawaian  string    `gorm:"null"`
	Jabatan            string    `gorm:"null"`
	UnitKerja          string    `gorm:"null"`
	PendidikanTerakhir string    `gorm:"null"`
	JurusanPendidikan  string    `gorm:"null"`
	TahunLulus         string    `gorm:"null"`
	TanggalMasuk       string    `gorm:"null"`
	SkPengangkatan     string    `gorm:"null"`
	TanggalSk          string    `gorm:"null"`
	MasaKerjaTahun     int       `gorm:"null"`
	MasaKerjaBulan     int       `gorm:"null"`
	StatusAktif        bool      `gorm:"null"`
	TanggalKeluar      string    `gorm:"null"`
	AlasanKeluar       string    `gorm:"null"`
	CreatedAt          time.Time `gorm:"null"`
	UpdatedAt          time.Time `gorm:"null"`
	CreatedBy          string    `gorm:"null"`
}

func (Pegawai) TableName() string {
	return "pegawai"
}
