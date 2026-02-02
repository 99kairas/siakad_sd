package entity

import "time"

type Wali struct {
	ID                  string    `gorm:"primaryKey;not null"`
	UserID              string    `gorm:"null"`
	NIK                 string    `gorm:"unique"`
	NamaLengkap         string    `gorm:"null"`
	JenisKelamin        string    `gorm:"null"`
	TempatLahir         string    `gorm:"null"`
	TanggalLahir        string    `gorm:"null"`
	Agama               string    `gorm:"null"`
	Kewarganegaraan     string    `gorm:"null"`
	PendidikanTerakhir  string    `gorm:"null"`
	Pekerjaan           string    `gorm:"null"`
	Jabatan             string    `gorm:"null"`
	PenghasilanPerBulan float64   `gorm:"null"`
	Alamat              string    `gorm:"null"`
	RtRw                string    `gorm:"null"`
	Kelurahan           string    `gorm:"null"`
	Kecamatan           string    `gorm:"null"`
	Kota                string    `gorm:"null"`
	Provinsi            string    `gorm:"null"`
	KodePos             string    `gorm:"null"`
	NoTelp              string    `gorm:"null"`
	NoHp                string    `gorm:"null"`
	Email               string    `gorm:"null"`
	FotoUrl             string    `gorm:"null"`
	StatusAktif         bool      `gorm:"null"`
	CreatedAt           time.Time `gorm:"null"`
	UpdatedAt           time.Time `gorm:"null"`
	CreatedBy           string    `gorm:"null"`
}

func (Wali) TableName() string {
	return "wali"
}
