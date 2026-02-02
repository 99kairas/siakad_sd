package entity

import "time"

type JadwalPelajaran struct {
	ID              string    `gorm:"primaryKey;not null"`
	KelasID         string    `gorm:"null"`
	MataPelajaranID string    `gorm:"null"`
	GuruID          string    `gorm:"null"`
	TahunAjaran     string    `gorm:"null"`
	Semester        string    `gorm:"null"`
	Hari            string    `gorm:"null"`
	JamKe           int       `gorm:"null"`
	JamMulai        string    `gorm:"null"`
	JamSelesai      string    `gorm:"null"`
	Ruang           string    `gorm:"null"`
	IsActive        bool      `gorm:"null"`
	CreatedAt       time.Time `gorm:"null"`
	UpdatedAt       time.Time `gorm:"null"`
}

func (JadwalPelajaran) TableName() string {
	return "jadwal_pelajaran"
}
