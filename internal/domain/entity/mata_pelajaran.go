package entity

import "time"

type MataPelajaran struct {
	ID               string    `gorm:"primaryKey;not null"`
	KodeMapel        string    `gorm:"unique"`
	NamaMapel        string    `gorm:"null"`
	NamaMapelEnglish string    `gorm:"null"`
	Kelompok         string    `gorm:"null"`
	Jenis            string    `gorm:"null"`
	TingkatKelas     string    `gorm:"null"`
	KKM              float64   `gorm:"null"`
	Urutan           int       `gorm:"null"`
	IsActive         bool      `gorm:"null"`
	CreatedAt        time.Time `gorm:"null"`
	UpdatedAt        time.Time `gorm:"null"`
}

func (MataPelajaran) TableName() string {
	return "mata_pelajaran"
}
