package dto

type CreatePegawaiRequest struct {
	NIP                string `json:"nip" binding:"required"`
	NIK                string `json:"nik" binding:"required"`
	NamaLengkap        string `json:"nama_lengkap" binding:"required"`
	GelarDepan         string `json:"gelar_depan"`
	GelarBelakang      string `json:"gelar_belakang"`
	JenisKelamin       string `json:"jenis_kelamin" binding:"required,oneof=L P"`
	TempatLahir        string `json:"tempat_lahir"`
	TanggalLahir       string `json:"tanggal_lahir"`
	Agama              string `json:"agama"`
	StatusPerkawinan   string `json:"status_perkawinan"`
	Alamat             string `json:"alamat"`
	RtRw               string `json:"rt_rw"`
	Kelurahan          string `json:"kelurahan"`
	Kecamatan          string `json:"kecamatan"`
	Kota               string `json:"kota"`
	Provinsi           string `json:"provinsi"`
	KodePos            string `json:"kode_pos"`
	NoTelp             string `json:"no_telp"`
	NoHp               string `json:"no_hp"`
	Email              string `json:"email" binding:"omitempty,email"`
	JenisPtk           string `json:"jenis_ptk"`
	StatusKepegawaian  string `json:"status_kepegawaian"`
	Jabatan            string `json:"jabatan"`
	UnitKerja          string `json:"unit_kerja"`
	PendidikanTerakhir string `json:"pendidikan_terakhir"`
	JurusanPendidikan  string `json:"jurusan_pendidikan"`
	TahunLulus         string `json:"tahun_lulus"`
	TanggalMasuk       string `json:"tanggal_masuk"`
	SkPengangkatan     string `json:"sk_pengangkatan"`
	TanggalSk          string `json:"tanggal_sk"`
}

type UpdatePegawaiRequest struct {
	NamaLengkap      string `json:"nama_lengkap"`
	GelarDepan       string `json:"gelar_depan"`
	GelarBelakang    string `json:"gelar_belakang"`
	JenisKelamin     string `json:"jenis_kelamin" binding:"omitempty,oneof=L P"`
	TempatLahir      string `json:"tempat_lahir"`
	TanggalLahir     string `json:"tanggal_lahir"`
	Agama            string `json:"agama"`
	StatusPerkawinan string `json:"status_perkawinan"`
	Alamat           string `json:"alamat"`
	NoTelp           string `json:"no_telp"`
	NoHp             string `json:"no_hp"`
	Email            string `json:"email" binding:"omitempty,email"`
	Jabatan          string `json:"jabatan"`
	StatusAktif      *bool  `json:"status_aktif"`
}

type PegawaiResponse struct {
	ID                string `json:"id"`
	NIP               string `json:"nip"`
	NIK               string `json:"nik"`
	NamaLengkap       string `json:"nama_lengkap"`
	GelarDepan        string `json:"gelar_depan"`
	GelarBelakang     string `json:"gelar_belakang"`
	JenisKelamin      string `json:"jenis_kelamin"`
	TempatLahir       string `json:"tempat_lahir"`
	TanggalLahir      string `json:"tanggal_lahir"`
	Email             string `json:"email"`
	NoHp              string `json:"no_hp"`
	Jabatan           string `json:"jabatan"`
	StatusKepegawaian string `json:"status_kepegawaian"`
	StatusAktif       bool   `json:"status_aktif"`
	FotoUrl           string `json:"foto_url"`
}
