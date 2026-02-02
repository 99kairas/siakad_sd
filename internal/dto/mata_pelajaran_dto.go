package dto

type CreateMataPelajaranRequest struct {
	KodeMapel        string  `json:"kode_mapel" binding:"required"`
	NamaMapel        string  `json:"nama_mapel" binding:"required"`
	NamaMapelEnglish string  `json:"nama_mapel_english"`
	Kelompok         string  `json:"kelompok"`
	Jenis            string  `json:"jenis"`
	TingkatKelas     string  `json:"tingkat_kelas"`
	KKM              float64 `json:"kkm"`
	Urutan           int     `json:"urutan"`
}

type UpdateMataPelajaranRequest struct {
	NamaMapel        string  `json:"nama_mapel"`
	NamaMapelEnglish string  `json:"nama_mapel_english"`
	Kelompok         string  `json:"kelompok"`
	Jenis            string  `json:"jenis"`
	TingkatKelas     string  `json:"tingkat_kelas"`
	KKM              float64 `json:"kkm"`
	IsActive         *bool   `json:"is_active"`
}

type MataPelajaranResponse struct {
	ID               string  `json:"id"`
	KodeMapel        string  `json:"kode_mapel"`
	NamaMapel        string  `json:"nama_mapel"`
	NamaMapelEnglish string  `json:"nama_mapel_english"`
	Kelompok         string  `json:"kelompok"`
	Jenis            string  `json:"jenis"`
	TingkatKelas     string  `json:"tingkat_kelas"`
	KKM              float64 `json:"kkm"`
	Urutan           int     `json:"urutan"`
	IsActive         bool    `json:"is_active"`
}
