package entity

import "time"

type KalenderAkademik struct {
	ID             string    `gorm:"primaryKey;not null"`
	TahunAjaran    string    `gorm:"null"`
	Semester       string    `gorm:"null"`
	JenisKegiatan  string    `gorm:"null"`
	NamaKegiatan   string    `gorm:"null"`
	Deskripsi      string    `gorm:"null"`
	TanggalMulai   string    `gorm:"null"`
	TanggalSelesai string    `gorm:"null"`
	WarnaKalender  string    `gorm:"null"`
	IsLibur        bool      `gorm:"null"`
	IsActive       bool      `gorm:"null"`
	CreatedBy      string    `gorm:"null"`
	CreatedAt      time.Time `gorm:"null"`
	UpdatedAt      time.Time `gorm:"null"`
}

func (KalenderAkademik) TableName() string {
	return "kalender_akademik"
}
