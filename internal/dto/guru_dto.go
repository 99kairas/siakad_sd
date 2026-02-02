package dto

type CreateGuruRequest struct {
	PegawaiID          string `json:"pegawai_id" binding:"required"`
	StatusSertifikasi  string `json:"status_sertifikasi"`
	NoSertifikat       string `json:"no_sertifikat"`
	TahunSertifikasi   string `json:"tahun_sertifikasi"`
	MataPelajaranUtama string `json:"mata_pelajaran_utama"`
	IsWaliKelas        bool   `json:"is_wali_kelas"`
	IsPembinaEkskul    bool   `json:"is_pembina_ekskul"`
}

type UpdateGuruRequest struct {
	StatusSertifikasi  string `json:"status_sertifikasi"`
	NoSertifikat       string `json:"no_sertifikat"`
	TahunSertifikasi   string `json:"tahun_sertifikasi"`
	MataPelajaranUtama string `json:"mata_pelajaran_utama"`
	IsWaliKelas        *bool  `json:"is_wali_kelas"`
	IsPembinaEkskul    *bool  `json:"is_pembina_ekskul"`
}

type GuruResponse struct {
	ID                 string `json:"id"`
	PegawaiID          string `json:"pegawai_id"`
	NamaPegawai        string `json:"nama_pegawai,omitempty"`
	StatusSertifikasi  string `json:"status_sertifikasi"`
	NoSertifikat       string `json:"no_sertifikat"`
	MataPelajaranUtama string `json:"mata_pelajaran_utama"`
	IsWaliKelas        bool   `json:"is_wali_kelas"`
	IsPembinaEkskul    bool   `json:"is_pembina_ekskul"`
}
