package dto

type CreateSiswaRequest struct {
	NISN            string `json:"nisn" binding:"required"`
	NIS             string `json:"nis" binding:"required"`
	NamaLengkap     string `json:"nama_lengkap" binding:"required"`
	JenisKelamin    string `json:"jenis_kelamin" binding:"required,oneof=L P"`
	TempatLahir     string `json:"tempat_lahir"`
	TanggalLahir    string `json:"tanggal_lahir"`
	Agama           string `json:"agama"`
	Kewarganegaraan string `json:"kewarganegaraan"`
	AnakKe          int    `json:"anak_ke"`
	JumlahSaudara   int    `json:"jumlah_saudara"`
	Alamat          string `json:"alamat"`
	RtRw            string `json:"rt_rw"`
	Kelurahan       string `json:"kelurahan"`
	Kecamatan       string `json:"kecamatan"`
	Kota            string `json:"kota"`
	Provinsi        string `json:"provinsi"`
	KodePos         string `json:"kode_pos"`
	NoTelpRumah     string `json:"no_telp_rumah"`
	Transportasi    string `json:"transportasi"`
	GolonganDarah   string `json:"golongan_darah"`
	TanggalMasuk    string `json:"tanggal_masuk"`
	AsalSekolah     string `json:"asal_sekolah"`
}

type UpdateSiswaRequest struct {
	NamaLengkap     string `json:"nama_lengkap"`
	JenisKelamin    string `json:"jenis_kelamin" binding:"omitempty,oneof=L P"`
	TempatLahir     string `json:"tempat_lahir"`
	TanggalLahir    string `json:"tanggal_lahir"`
	Agama           string `json:"agama"`
	Alamat          string `json:"alamat"`
	NoTelpRumah     string `json:"no_telp_rumah"`
	TinggiBadan     int    `json:"tinggi_badan"`
	BeratBadan      int    `json:"berat_badan"`
	GolonganDarah   string `json:"golongan_darah"`
	RiwayatPenyakit string `json:"riwayat_penyakit"`
	StatusSiswa     string `json:"status_siswa"`
}

type SiswaResponse struct {
	ID           string `json:"id"`
	NISN         string `json:"nisn"`
	NIS          string `json:"nis"`
	NamaLengkap  string `json:"nama_lengkap"`
	JenisKelamin string `json:"jenis_kelamin"`
	TempatLahir  string `json:"tempat_lahir"`
	TanggalLahir string `json:"tanggal_lahir"`
	Agama        string `json:"agama"`
	Alamat       string `json:"alamat"`
	FotoUrl      string `json:"foto_url"`
	StatusSiswa  string `json:"status_siswa"`
	TanggalMasuk string `json:"tanggal_masuk"`
}
