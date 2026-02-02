package usecase

import (
	"errors"
	"siakad_sd/internal/domain/entity"
	"siakad_sd/internal/domain/repository"
	"siakad_sd/internal/dto"
	"time"

	"github.com/google/uuid"
)

type SiswaUsecase interface {
	Create(req *dto.CreateSiswaRequest) (*dto.SiswaResponse, error)
	GetByID(id string) (*dto.SiswaResponse, error)
	GetByNISN(nisn string) (*dto.SiswaResponse, error)
	GetByNIS(nis string) (*dto.SiswaResponse, error)
	GetAll() ([]dto.SiswaResponse, error)
	GetByStatus(status string) ([]dto.SiswaResponse, error)
	Update(id string, req *dto.UpdateSiswaRequest) (*dto.SiswaResponse, error)
	Delete(id string) error
}

type siswaUsecase struct {
	siswaRepo repository.SiswaRepository
}

func NewSiswaUsecase(siswaRepo repository.SiswaRepository) SiswaUsecase {
	return &siswaUsecase{
		siswaRepo: siswaRepo,
	}
}

func (u *siswaUsecase) Create(req *dto.CreateSiswaRequest) (*dto.SiswaResponse, error) {
	existing, _ := u.siswaRepo.FindByNISN(req.NISN)
	if existing != nil {
		return nil, errors.New("NISN sudah terdaftar")
	}
	existing, _ = u.siswaRepo.FindByNIS(req.NIS)
	if existing != nil {
		return nil, errors.New("NIS sudah terdaftar")
	}

	siswa := &entity.Siswa{
		ID:              uuid.New().String(),
		NISN:            req.NISN,
		NIS:             req.NIS,
		NamaLengkap:     req.NamaLengkap,
		JenisKelamin:    req.JenisKelamin,
		TempatLahir:     req.TempatLahir,
		TanggalLahir:    req.TanggalLahir,
		Agama:           req.Agama,
		Kewarganegaraan: req.Kewarganegaraan,
		AnakKe:          req.AnakKe,
		JumlahSaudara:   req.JumlahSaudara,
		Alamat:          req.Alamat,
		RtRw:            req.RtRw,
		Kelurahan:       req.Kelurahan,
		Kecamatan:       req.Kecamatan,
		Kota:            req.Kota,
		Provinsi:        req.Provinsi,
		KodePos:         req.KodePos,
		NoTelpRumah:     req.NoTelpRumah,
		Transportasi:    req.Transportasi,
		GolonganDarah:   req.GolonganDarah,
		TanggalMasuk:    req.TanggalMasuk,
		AsalSekolah:     req.AsalSekolah,
		StatusSiswa:     "Aktif",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := u.siswaRepo.Create(siswa); err != nil {
		return nil, err
	}

	return u.mapToResponse(siswa), nil
}

func (u *siswaUsecase) GetByID(id string) (*dto.SiswaResponse, error) {
	siswa, err := u.siswaRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return u.mapToResponse(siswa), nil
}

func (u *siswaUsecase) GetByNISN(nisn string) (*dto.SiswaResponse, error) {
	siswa, err := u.siswaRepo.FindByNISN(nisn)
	if err != nil {
		return nil, err
	}
	return u.mapToResponse(siswa), nil
}

func (u *siswaUsecase) GetByNIS(nis string) (*dto.SiswaResponse, error) {
	siswa, err := u.siswaRepo.FindByNIS(nis)
	if err != nil {
		return nil, err
	}
	return u.mapToResponse(siswa), nil
}

func (u *siswaUsecase) GetAll() ([]dto.SiswaResponse, error) {
	siswas, err := u.siswaRepo.FindAll()
	if err != nil {
		return nil, err
	}

	var responses []dto.SiswaResponse
	for _, s := range siswas {
		responses = append(responses, *u.mapToResponse(&s))
	}
	return responses, nil
}

func (u *siswaUsecase) GetByStatus(status string) ([]dto.SiswaResponse, error) {
	siswas, err := u.siswaRepo.FindByStatus(status)
	if err != nil {
		return nil, err
	}

	var responses []dto.SiswaResponse
	for _, s := range siswas {
		responses = append(responses, *u.mapToResponse(&s))
	}
	return responses, nil
}

func (u *siswaUsecase) Update(id string, req *dto.UpdateSiswaRequest) (*dto.SiswaResponse, error) {
	siswa, err := u.siswaRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.NamaLengkap != "" {
		siswa.NamaLengkap = req.NamaLengkap
	}
	if req.Alamat != "" {
		siswa.Alamat = req.Alamat
	}
	if req.TinggiBadan != 0 {
		siswa.TinggiBadan = req.TinggiBadan
	}
	if req.BeratBadan != 0 {
		siswa.BeratBadan = req.BeratBadan
	}
	if req.StatusSiswa != "" {
		siswa.StatusSiswa = req.StatusSiswa
	}

	siswa.UpdatedAt = time.Now()

	if err := u.siswaRepo.Update(siswa); err != nil {
		return nil, err
	}

	return u.mapToResponse(siswa), nil
}

func (u *siswaUsecase) Delete(id string) error {
	return u.siswaRepo.Delete(id)
}

func (u *siswaUsecase) mapToResponse(siswa *entity.Siswa) *dto.SiswaResponse {
	return &dto.SiswaResponse{
		ID:           siswa.ID,
		NISN:         siswa.NISN,
		NIS:          siswa.NIS,
		NamaLengkap:  siswa.NamaLengkap,
		JenisKelamin: siswa.JenisKelamin,
		TempatLahir:  siswa.TempatLahir,
		TanggalLahir: siswa.TanggalLahir,
		Agama:        siswa.Agama,
		Alamat:       siswa.Alamat,
		FotoUrl:      siswa.FotoUrl,
		StatusSiswa:  siswa.StatusSiswa,
		TanggalMasuk: siswa.TanggalMasuk,
	}
}
