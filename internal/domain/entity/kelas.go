package entity

import "time"

type Kelas struct {
	ID                   string    `gorm:"primaryKey;not null"`
	KodeKelas            string    `gorm:"unique"`
	NamaKelas            string    `gorm:"null"`
	Tingkat              string    `gorm:"null"`
	TahunAjaran          string    `gorm:"null"`
	Semester             string    `gorm:"null"`
	WaliKelasID          string    `gorm:"null"`
	RuangKelas           string    `gorm:"null"`
	KapasitasMaksimal    int       `gorm:"null"`
	JumlahSiswaLaki      int       `gorm:"null"`
	JumlahSiswaPerempuan int       `gorm:"null"`
	JumlahSiswaTotal     int       `gorm:"null"`
	IsActive             bool      `gorm:"null"`
	CreatedAt            time.Time `gorm:"null"`
	UpdatedAt            time.Time `gorm:"null"`
}

func (Kelas) TableName() string {
	return "kelas"
}
