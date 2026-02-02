package dto

type CreateKelasRequest struct {
	KodeKelas         string `json:"kode_kelas" binding:"required"`
	NamaKelas         string `json:"nama_kelas" binding:"required"`
	Tingkat           string `json:"tingkat" binding:"required"`
	TahunAjaran       string `json:"tahun_ajaran" binding:"required"`
	Semester          string `json:"semester" binding:"required"`
	WaliKelasID       string `json:"wali_kelas_id"`
	RuangKelas        string `json:"ruang_kelas"`
	KapasitasMaksimal int    `json:"kapasitas_maksimal"`
}

type UpdateKelasRequest struct {
	NamaKelas         string `json:"nama_kelas"`
	WaliKelasID       string `json:"wali_kelas_id"`
	RuangKelas        string `json:"ruang_kelas"`
	KapasitasMaksimal int    `json:"kapasitas_maksimal"`
	IsActive          *bool  `json:"is_active"`
}

type KelasResponse struct {
	ID                   string `json:"id"`
	KodeKelas            string `json:"kode_kelas"`
	NamaKelas            string `json:"nama_kelas"`
	Tingkat              string `json:"tingkat"`
	TahunAjaran          string `json:"tahun_ajaran"`
	Semester             string `json:"semester"`
	WaliKelasID          string `json:"wali_kelas_id"`
	NamaWaliKelas        string `json:"nama_wali_kelas,omitempty"`
	JumlahSiswaLaki      int    `json:"jumlah_siswa_laki"`
	JumlahSiswaPerempuan int    `json:"jumlah_siswa_perempuan"`
	JumlahSiswaTotal     int    `json:"jumlah_siswa_total"`
	KapasitasMaksimal    int    `json:"kapasitas_maksimal"`
	IsActive             bool   `json:"is_active"`
}
