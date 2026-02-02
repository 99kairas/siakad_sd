package handler

import (
	"net/http"
	"siakad_sd/internal/dto"
	"siakad_sd/internal/usecase"
	"siakad_sd/pkg/response"

	"github.com/gin-gonic/gin"
)

type SiswaHandler struct {
	siswaUsecase usecase.SiswaUsecase
}

func NewSiswaHandler(siswaUsecase usecase.SiswaUsecase) *SiswaHandler {
	return &SiswaHandler{
		siswaUsecase: siswaUsecase,
	}
}

func (h *SiswaHandler) Create(c *gin.Context) {
	var req dto.CreateSiswaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	siswa, err := h.siswaUsecase.Create(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to create siswa", err)
		return
	}

	response.Success(c, http.StatusCreated, "Siswa created successfully", siswa)
}

func (h *SiswaHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	siswa, err := h.siswaUsecase.GetByID(id)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Siswa not found", err)
		return
	}

	response.Success(c, http.StatusOK, "Siswa retrieved successfully", siswa)
}

func (h *SiswaHandler) GetAll(c *gin.Context) {
	siswas, err := h.siswaUsecase.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to get siswas", err)
		return
	}

	response.Success(c, http.StatusOK, "Siswas retrieved successfully", siswas)
}

func (h *SiswaHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateSiswaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	siswa, err := h.siswaUsecase.Update(id, &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Failed to update siswa", err)
		return
	}

	response.Success(c, http.StatusOK, "Siswa updated successfully", siswa)
}

func (h *SiswaHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.siswaUsecase.Delete(id); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to delete siswa", err)
		return
	}

	response.Success(c, http.StatusOK, "Siswa deleted successfully", nil)
}
