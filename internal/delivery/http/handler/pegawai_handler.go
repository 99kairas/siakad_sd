package handler

import (
	"net/http"
	"siakad_sd/internal/dto"
	"siakad_sd/internal/usecase"
	"siakad_sd/pkg/response"

	"github.com/gin-gonic/gin"
)

type PegawaiHandler struct {
	pegawaiUsecase usecase.PegawaiUsecase
}

func NewPegawaiHandler(pegawaiUsecase usecase.PegawaiUsecase) *PegawaiHandler {
	return &PegawaiHandler{
		pegawaiUsecase: pegawaiUsecase,
	}
}

func (h *PegawaiHandler) Create(c *gin.Context) {
	var req dto.CreatePegawaiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	pegawai, err := h.pegawaiUsecase.Create(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to create pegawai", err)
		return
	}

	response.Success(c, http.StatusCreated, "Pegawai created successfully", pegawai)
}

func (h *PegawaiHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	pegawai, err := h.pegawaiUsecase.GetByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Pegawai not found", err)
		return
	}

	response.Success(c, http.StatusOK, "Pegawai retrieved successfully", pegawai)
}

func (h *PegawaiHandler) GetAll(c *gin.Context) {
	pegawais, err := h.pegawaiUsecase.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to get pegawais", err)
		return
	}

	response.Success(c, http.StatusOK, "Pegawais retrieved successfully", pegawais)
}

func (h *PegawaiHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdatePegawaiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	pegawai, err := h.pegawaiUsecase.Update(id, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to update pegawai", err)
		return
	}

	response.Success(c, http.StatusOK, "Pegawai updated successfully", pegawai)
}

func (h *PegawaiHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.pegawaiUsecase.Delete(id); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to delete pegawai", err)
		return
	}

	response.Success(c, http.StatusOK, "Pegawai deleted successfully", nil)
}
