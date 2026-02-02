package entity

import "time"

type Kegiatan struct {
	ID                  string    `gorm:"primaryKey;not null"`
	KodeKegiatan        string    `gorm:"null"`
	JudulKegiatan       string    `gorm:"null"`
	JenisKegiatan       string    `gorm:"null"`
	Kategori            string    `gorm:"null"`
	TanggalMulai        string    `gorm:"null"`
	TanggalSelesai      string    `gorm:"null"`
	WaktuMulai          string    `gorm:"null"`
	WaktuSelesai        string    `gorm:"null"`
	Tempat              string    `gorm:"null"`
	AlamatLengkap       string    `gorm:"null"`
	PenanggungJawabID   string    `gorm:"null"`
	KoordinatorID       string    `gorm:"null"`
	TargetPeserta       int       `gorm:"null"`
	KelasTarget         string    `gorm:"null"`
	JumlahPesertaTarget int       `gorm:"null"`
	JumlahPesertaAktual int       `gorm:"null"`
	Anggaran            float64   `gorm:"null"`
	SumberDana          string    `gorm:"null"`
	Deskripsi           string    `gorm:"null"`
	Rundown             string    `gorm:"null"`
	FotoUrl             string    `gorm:"null"`
	DokumenUrl          string    `gorm:"null"`
	Status              string    `gorm:"null"`
	CreatedBy           string    `gorm:"null"`
	CreatedAt           time.Time `gorm:"null"`
	UpdatedAt           time.Time `gorm:"null"`
}

func (Kegiatan) TableName() string {
	return "kegiatan"
}
