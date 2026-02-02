package entity

import "time"

type Rapor struct {
	ID               string    `gorm:"primaryKey;not null"`
	SiswaID          string    `gorm:"null"`
	KelasID          string    `gorm:"null"`
	TahunAjaran      string    `gorm:"null"`
	Semester         string    `gorm:"null"`
	TanggalRapor     string    `gorm:"null"`
	CatatanWaliKelas string    `gorm:"null"`
	Sakit            int       `gorm:"null"`
	Izin             int       `gorm:"null"`
	Alpha            int       `gorm:"null"`
	TinggiBadan      float64   `gorm:"null"`
	BeratBadan       float64   `gorm:"null"`
	Status           string    `gorm:"null"`
	CreatedBy        string    `gorm:"null"`
	CreatedAt        time.Time `gorm:"null"`
	UpdatedAt        time.Time `gorm:"null"`
}

func (Rapor) TableName() string {
	return "rapor"
}
