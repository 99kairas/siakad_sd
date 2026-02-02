package usecase

import (
	"errors"
	"siakad_sd/internal/domain/entity"
	"siakad_sd/internal/domain/repository"
	"siakad_sd/internal/dto"
	"time"

	"github.com/google/uuid"
)

type PegawaiUsecase interface {
	Create(req *dto.CreatePegawaiRequest) (*dto.PegawaiResponse, error)
	GetByID(id string) (*dto.PegawaiResponse, error)
	GetByNIP(nip string) (*dto.PegawaiResponse, error)
	GetAll() ([]dto.PegawaiResponse, error)
	Update(id string, req *dto.UpdatePegawaiRequest) (*dto.PegawaiResponse, error)
	Delete(id string) error
}

type pegawaiUsecase struct {
	pegawaiRepo repository.PegawaiRepository
}

func NewPegawaiUsecase(pegawaiRepo repository.PegawaiRepository) PegawaiUsecase {
	return &pegawaiUsecase{
		pegawaiRepo: pegawaiRepo,
	}
}

func (u *pegawaiUsecase) Create(req *dto.CreatePegawaiRequest) (*dto.PegawaiResponse, error) {
	existing, _ := u.pegawaiRepo.FindByNIP(req.NIP)
	if existing != nil {
		return nil, errors.New("NIP sudah terdaftar")
	}
	existing, _ = u.pegawaiRepo.FindByNIK(req.NIK)
	if existing != nil {
		return nil, errors.New("NIK sudah terdaftar")
	}

	pegawai := &entity.Pegawai{
		ID:                 uuid.New().String(),
		NIP:                req.NIP,
		NIK:                req.NIK,
		NamaLengkap:        req.NamaLengkap,
		GelarDepan:         req.GelarDepan,
		GelarBelakang:      req.GelarBelakang,
		JenisKelamin:       req.JenisKelamin,
		TempatLahir:        req.TempatLahir,
		TanggalLahir:       req.TanggalLahir,
		Agama:              req.Agama,
		StatusPerkawinan:   req.StatusPerkawinan,
		Alamat:             req.Alamat,
		RtRw:               req.RtRw,
		Kelurahan:          req.Kelurahan,
		Kecamatan:          req.Kecamatan,
		Kota:               req.Kota,
		Provinsi:           req.Provinsi,
		KodePos:            req.KodePos,
		NoTelp:             req.NoTelp,
		NoHp:               req.NoHp,
		Email:              req.Email,
		JenisPtk:           req.JenisPtk,
		StatusKepegawaian:  req.StatusKepegawaian,
		Jabatan:            req.Jabatan,
		UnitKerja:          req.UnitKerja,
		PendidikanTerakhir: req.PendidikanTerakhir,
		JurusanPendidikan:  req.JurusanPendidikan,
		TahunLulus:         req.TahunLulus,
		TanggalMasuk:       req.TanggalMasuk,
		SkPengangkatan:     req.SkPengangkatan,
		TanggalSk:          req.TanggalSk,
		StatusAktif:        true,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	if err := u.pegawaiRepo.Create(pegawai); err != nil {
		return nil, err
	}

	return u.mapToResponse(pegawai), nil
}

func (u *pegawaiUsecase) GetByID(id string) (*dto.PegawaiResponse, error) {
	pegawai, err := u.pegawaiRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return u.mapToResponse(pegawai), nil
}

func (u *pegawaiUsecase) GetByNIP(nip string) (*dto.PegawaiResponse, error) {
	pegawai, err := u.pegawaiRepo.FindByNIP(nip)
	if err != nil {
		return nil, err
	}
	return u.mapToResponse(pegawai), nil
}

func (u *pegawaiUsecase) GetAll() ([]dto.PegawaiResponse, error) {
	pegawais, err := u.pegawaiRepo.FindAll()
	if err != nil {
		return nil, err
	}

	var responses []dto.PegawaiResponse
	for _, p := range pegawais {
		responses = append(responses, *u.mapToResponse(&p))
	}
	return responses, nil
}

func (u *pegawaiUsecase) Update(id string, req *dto.UpdatePegawaiRequest) (*dto.PegawaiResponse, error) {
	pegawai, err := u.pegawaiRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.NamaLengkap != "" {
		pegawai.NamaLengkap = req.NamaLengkap
	}
	if req.GelarDepan != "" {
		pegawai.GelarDepan = req.GelarDepan
	}
	if req.GelarBelakang != "" {
		pegawai.GelarBelakang = req.GelarBelakang
	}
	if req.JenisKelamin != "" {
		pegawai.JenisKelamin = req.JenisKelamin
	}
	if req.Alamat != "" {
		pegawai.Alamat = req.Alamat
	}
	if req.NoHp != "" {
		pegawai.NoHp = req.NoHp
	}
	if req.Email != "" {
		pegawai.Email = req.Email
	}
	if req.StatusAktif != nil {
		pegawai.StatusAktif = *req.StatusAktif
	}

	pegawai.UpdatedAt = time.Now()

	if err := u.pegawaiRepo.Update(pegawai); err != nil {
		return nil, err
	}

	return u.mapToResponse(pegawai), nil
}

func (u *pegawaiUsecase) Delete(id string) error {
	return u.pegawaiRepo.Delete(id)
}

func (u *pegawaiUsecase) mapToResponse(pegawai *entity.Pegawai) *dto.PegawaiResponse {
	return &dto.PegawaiResponse{
		ID:                pegawai.ID,
		NIP:               pegawai.NIP,
		NIK:               pegawai.NIK,
		NamaLengkap:       pegawai.NamaLengkap,
		GelarDepan:        pegawai.GelarDepan,
		GelarBelakang:     pegawai.GelarBelakang,
		JenisKelamin:      pegawai.JenisKelamin,
		TempatLahir:       pegawai.TempatLahir,
		TanggalLahir:      pegawai.TanggalLahir,
		Email:             pegawai.Email,
		NoHp:              pegawai.NoHp,
		Jabatan:           pegawai.Jabatan,
		StatusKepegawaian: pegawai.StatusKepegawaian,
		StatusAktif:       pegawai.StatusAktif,
		FotoUrl:           pegawai.FotoUrl,
	}
}
