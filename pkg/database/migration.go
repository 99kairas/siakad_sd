package database

import (
	"siakad_sd/internal/domain/entity"

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	return db.AutoMigrate(
		&entity.User{},
		&entity.Pegawai{},
		&entity.Guru{},
		&entity.Siswa{},
		&entity.Wali{},
		&entity.WaliSiswa{},
		&entity.Sekolah{},

		&entity.Kelas{},
		&entity.KelasSiswa{},
		&entity.MataPelajaran{},
		&entity.JadwalPelajaran{},
		&entity.Nilai{},
		&entity.Rapor{},
		&entity.RaporNilai{},

		&entity.Kehadiran{},
		&entity.Ekstrakurikuler{},
		&entity.EkstrakurikulerSiswa{},
		&entity.Kegiatan{},
		&entity.Prestasi{},
		&entity.KalenderAkademik{},

		&entity.Pengumuman{},
		&entity.Sarana{},
	)
}
