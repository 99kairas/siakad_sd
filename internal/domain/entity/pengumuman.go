package entity

import "time"

type Pengumuman struct {
	ID               string    `gorm:"primaryKey;not null"`
	KodePengumuman   string    `gorm:"null"`
	Judul            string    `gorm:"null"`
	Slug             string    `gorm:"unique"`
	IsiPengumuman    string    `gorm:"null"`
	Ringkasan        string    `gorm:"null"`
	Kategori         string    `gorm:"null"`
	Prioritas        string    `gorm:"null"`
	TargetPenerima   string    `gorm:"null"`
	KelasTarget      string    `gorm:"null"`
	TanggalPublikasi string    `gorm:"null"`
	TanggalBerakhir  string    `gorm:"null"`
	LampiranUrl      string    `gorm:"null"`
	ThumbnailUrl     string    `gorm:"null"`
	IsPublished      bool      `gorm:"null"`
	IsPinned         bool      `gorm:"null"`
	ViewsCount       int       `gorm:"null"`
	DibuatOleh       string    `gorm:"null"`
	CreatedAt        time.Time `gorm:"null"`
	UpdatedAt        time.Time `gorm:"null"`
}

func (Pengumuman) TableName() string {
	return "pengumuman"
}
