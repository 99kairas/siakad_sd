package entity

import "time"

type KelasSiswa struct {
	ID                 string    `gorm:"primaryKey;not null"`
	KelasID            string    `gorm:"null"`
	SiswaID            string    `gorm:"null"`
	TahunAjaran        string    `gorm:"null"`
	Semester           string    `gorm:"null"`
	TanggalMasukKelas  string    `gorm:"null"`
	TanggalKeluarKelas string    `gorm:"null"`
	NoUrutAbsen        int       `gorm:"null"`
	Status             string    `gorm:"null"`
	CreatedAt          time.Time `gorm:"null"`
	UpdatedAt          time.Time `gorm:"null"`
}

func (KelasSiswa) TableName() string {
	return "kelas_siswa"
}
