package entity

import "time"

type Kehadiran struct {
	ID             string    `gorm:"primaryKey;not null"`
	Tanggal        string    `gorm:"null"`
	SiswaID        string    `gorm:"null"`
	GuruID         string    `gorm:"null"`
	PegawaiID      string    `gorm:"null"`
	KelasID        string    `gorm:"null"`
	JenisKehadiran string    `gorm:"null"`
	Status         string    `gorm:"null"`
	WaktuMasuk     string    `gorm:"null"`
	WaktuKeluar    string    `gorm:"null"`
	Keterangan     string    `gorm:"null"`
	LampiranUrl    string    `gorm:"null"`
	CreatedBy      string    `gorm:"null"`
	CreatedAt      time.Time `gorm:"null"`
	UpdatedAt      time.Time `gorm:"null"`
}

func (Kehadiran) TableName() string {
	return "kehadiran"
}
