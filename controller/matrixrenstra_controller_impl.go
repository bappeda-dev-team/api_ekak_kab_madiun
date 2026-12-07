package controller

import (
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/web"
	"ekak_kabupaten_madiun/model/web/programkegiatan"
	"ekak_kabupaten_madiun/service"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/julienschmidt/httprouter"
)

type MatrixRenstraControllerImpl struct {
	MatrixRenstraService service.MatrixRenstraService
}

func NewMatrixRenstraControllerImpl(matrixRenstraService service.MatrixRenstraService) *MatrixRenstraControllerImpl {
	return &MatrixRenstraControllerImpl{MatrixRenstraService: matrixRenstraService}
}

// @Summary      Matrix Renstra
// @Description  Mendapatkan data matrix renstra berdasarkan kode OPD dan tahun.
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        kode_opd  path     string  true  "Kode OPD"   example("1.01.1.01.0.00.01.0000")
// @Param        tahun_awal  query     string  true  "Tahun Awal"      example("2025")
// @Param        tahun_akhir  query     string  true  "Tahun Akhir"      example("2026")
// @Success      200  {object}  web.WebResponse{data=[]programkegiatan.UrusanDetailResponse}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/opd/{kode_opd} [get]
func (controller *MatrixRenstraControllerImpl) GetByKodeSubKegiatan(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	kodeOpd := params.ByName("kode_opd")
	tahunAwal := request.URL.Query().Get("tahun_awal")
	tahunAkhir := request.URL.Query().Get("tahun_akhir")

	matrixRenstraResponses, err := controller.MatrixRenstraService.GetByKodeSubKegiatan(request.Context(), kodeOpd, tahunAwal, tahunAkhir)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   400,
			Status: "BAD_REQUEST",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   matrixRenstraResponses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

// @Summary      Matrix Renstra Versi Kedua
// @Description  Hierarki matrix renstra. Tiap kode memiliki indikator; 1 indikator berisi target per tahun pada rentang tahun_awal s.d. tahun_akhir. Tahun tanpa target diisi "-".
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        kode_opd  path     string  true  "Kode OPD"   example("1.01.1.01.0.00.01.0000")
// @Param        tahun_awal  query     string  true  "Tahun Awal"      example("2025")
// @Param        tahun_akhir  query     string  true  "Tahun Akhir"      example("2029")
// @Success      200  {object}  web.WebResponse{data=[]programkegiatan.UrusanDetailV2Response}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/v2/opd/{kode_opd} [get]
func (controller *MatrixRenstraControllerImpl) GetByKodeSubKegiatanVersiKedua(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	kodeOpd := params.ByName("kode_opd")
	tahunAwal := request.URL.Query().Get("tahun_awal")
	tahunAkhir := request.URL.Query().Get("tahun_akhir")

	matrixRenstraResponses, err := controller.MatrixRenstraService.GetByKodeSubKegiatanVersiKedua(request.Context(), kodeOpd, tahunAwal, tahunAkhir)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   400,
			Status: "BAD_REQUEST",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   matrixRenstraResponses,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

// @Summary      Matrix Renstra Versi Ketiga
// @Description  Hierarki matrix renstra V3. Indikator level Program menggunakan tb_master_indikator_program_kegiatan
// dan target dari tb_target_program_kegiatan (filter kode_opd + tahun). Level lain tetap dari tb_indikator_matrix.
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        kode_opd    path   string  true  "Kode OPD"
// @Param        tahun_awal  query  string  true  "Tahun Awal"
// @Param        tahun_akhir query  string  true  "Tahun Akhir"
// @Success      200  {object}  web.WebResponse{data=[]programkegiatan.UrusanDetailV2Response}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/v3/opd/{kode_opd} [get]
func (controller *MatrixRenstraControllerImpl) GetByKodeSubKegiatanVersiKetiga(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	kodeOpd := params.ByName("kode_opd")
	tahunAwal := request.URL.Query().Get("tahun_awal")
	tahunAkhir := request.URL.Query().Get("tahun_akhir")

	resp, err := controller.MatrixRenstraService.GetByKodeSubKegiatanVersiKetiga(request.Context(), kodeOpd, tahunAwal, tahunAkhir)
	if err != nil {
		helper.WriteToResponseBody(writer, web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "BAD_REQUEST",
			Data:   err.Error(),
		})
		return
	}
	helper.WriteToResponseBody(writer, web.WebResponse{Code: http.StatusOK, Status: "OK", Data: resp})
}

// @Summary      Create Indikator Renstra (multi target)
// @Description  Membuat satu atau lebih indikator. Setiap indikator boleh punya banyak target dengan tahun yang berbeda.
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        request  body  []programkegiatan.IndikatorRenstraV2CreateRequest  true  "Array indikator beserta target per tahun"
// @Success      200  {object}  web.WebResponse{data=[]programkegiatan.IndikatorV2UpsertResponse}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/indikator/create [post]
const matrixRenstraTargetJenis = "renstra"

func (controller *MatrixRenstraControllerImpl) CreateIndikatorV2(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	var requests []programkegiatan.IndikatorRenstraV2CreateRequest
	helper.ReadFromRequestBody(request, &requests)
	for i := range requests {
		for j := range requests[i].Target {
			requests[i].Target[j].Jenis = matrixRenstraTargetJenis
		}
	}
	resp, err := controller.MatrixRenstraService.CreateIndikatorV2(request.Context(), requests)
	if err != nil {
		helper.WriteToResponseBody(writer, web.WebResponse{
			Code: http.StatusBadRequest, Status: "BAD REQUEST", Data: err.Error(),
		})
		return
	}
	helper.WriteToResponseBody(writer, web.WebResponse{
		Code: http.StatusOK, Status: "success create indikator renstra", Data: resp,
	})
}

// @Summary      Update Indikator Renstra
// @Description  Mengubah teks indikator saja (tb_indikator_matrix). Target tidak diubah.
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        request  body  programkegiatan.IndikatorRenstraUpdateRequest  true  "Kode indikator dan teks indikator baru"
// @Success      200  {object}  web.WebResponse{data=programkegiatan.IndikatorRenstraUpdateResponse}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/indikator/update [put]
func (controller *MatrixRenstraControllerImpl) UpdateIndikatorRenstra(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	var req programkegiatan.IndikatorRenstraUpdateRequest
	helper.ReadFromRequestBody(request, &req)
	resp, err := controller.MatrixRenstraService.UpdateIndikatorRenstra(request.Context(), req)
	if err != nil {
		helper.WriteToResponseBody(writer, web.WebResponse{
			Code: http.StatusBadRequest, Status: "BAD REQUEST", Data: err.Error(),
		})
		return
	}
	helper.WriteToResponseBody(writer, web.WebResponse{
		Code: http.StatusOK, Status: "success update indikator renstra", Data: resp,
	})
}

// @Summary      Upsert Target Renstra
// @Description  Menambah atau mengubah target pada tahun yang dipilih untuk suatu indikator.
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        request  body  programkegiatan.TargetRenstraUpsertRequest  true  "Target per tahun"
// @Success      200  {object}  web.WebResponse{data=programkegiatan.TargetResponse}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/target/upsert [post]
func (controller *MatrixRenstraControllerImpl) UpsertTarget(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	var req programkegiatan.TargetRenstraUpsertRequest
	helper.ReadFromRequestBody(request, &req)
	resp, err := controller.MatrixRenstraService.UpsertTarget(request.Context(), req)
	if err != nil {
		helper.WriteToResponseBodyWstatus(writer, web.WebResponse{
			Code: http.StatusBadRequest, Status: "BAD REQUEST", Data: err.Error(),
		})
		return
	}
	helper.WriteToResponseBodyWstatus(writer, web.WebResponse{
		Code: http.StatusOK, Status: "success upsert target renstra", Data: resp,
	})
}

// @Summary      Delete Indikator Renstra
// @Description  Menghapus data indikator renstra yang sudah ada berdasarkan Kode Indikator.
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        kode_indikator  path     string  true  "Kode Indikator"   example("RENS-1.01.1.01.0.00.01.0000-2025-01")
// @Success      200  {object}  web.WebResponse{data=string}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/indikator/delete/{kode_indikator} [delete]
func (controller *MatrixRenstraControllerImpl) DeleteIndikator(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	kodeIndikator := params.ByName("kode_indikator")

	err := controller.MatrixRenstraService.DeleteIndikator(request.Context(), kodeIndikator)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "BAD REQUEST",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}
	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "success delete indikator",
		Data:   nil,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

// @Summary      Upsert Anggaran Renstra
// @Description  Upsert anggaran renstra.
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        request  body  programkegiatan.AnggaranRenstraRequest  true  "Anggaran Renstra"
// @Success      200  {object}  web.WebResponse{data=programkegiatan.AnggaranRenstraResponse}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix_renstra/anggaran/upsert [post]
func (controller *MatrixRenstraControllerImpl) UpsertAnggaran(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	AnggaranRenstraRequest := programkegiatan.AnggaranRenstraRequest{}
	helper.ReadFromRequestBody(request, &AnggaranRenstraRequest)

	AnggaranRenstraResponse, err := controller.MatrixRenstraService.UpsertAnggaran(request.Context(), AnggaranRenstraRequest)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "BAD REQUEST",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}
	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "success upsert anggaran renstra",
		Data:   AnggaranRenstraResponse,
	}
	helper.WriteToResponseBody(writer, webResponse)

}

// @Summary      Upsert Batch Indikator Renstra
// @Description  kode_indikator kosong = create baru, isi = update
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        request  body  []programkegiatan.IndikatorRenstraCreateRequest  true  "Array of indikator"
// @Success      200  {object}  web.WebResponse{data=[]programkegiatan.IndikatorResponse}
// @Security     BearerAuth
// @Router       /matrix_renstra/indikator/upsert [post]
func (controller *MatrixRenstraControllerImpl) UpsertBatchIndikator(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	var requests []programkegiatan.IndikatorRenstraCreateRequest
	helper.ReadFromRequestBody(request, &requests)
	resp, err := controller.MatrixRenstraService.UpsertBatchIndikator(request.Context(), requests)
	if err != nil {
		helper.WriteToResponseBody(writer, web.WebResponse{
			Code: http.StatusBadRequest, Status: "BAD REQUEST", Data: err.Error(),
		})
		return
	}
	helper.WriteToResponseBody(writer, web.WebResponse{
		Code: http.StatusOK, Status: "success upsert indikator renstra", Data: resp,
	})
}

// @Summary      Pengampu Subkegiatan
// @Description  Pelaksana Subkegiatan Renstra dalam periode (tahun_awal - tahun_akhir)
// @Tags         Matrix Renstra
// @Accept       json
// @Produce      json
// @Param        kode_subkegiatan   path   string  true  "Kode Subkegiatan"   example("2.19.03.2.03.0004")
// @Param        kode_opd           query  string  true  "Kode OPD"           example("1.01.1.01.0.00.01.0000")
// @Param        tahun_awal         query  string  true  "Tahun Awal"         example("2025")
// @Param        tahun_akhir        query  string  true  "Tahun Akhir"        example("2029")
// @Success      200  {object}  web.WebResponse{data=[]programkegiatan.UrusanDetailV2Response}
// @Failure      400  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /matrix-renstra/pengampu-subkegiatan [get]
func (controller *MatrixRenstraControllerImpl) GetPengampuSubKegiatan(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	kodeSubKegiatan := request.URL.Query().Get("kode_subkegiatan")
	kodeOpd := request.URL.Query().Get("kode_opd")
	tahunAwal := request.URL.Query().Get("tahun_awal")
	tahunAkhir := request.URL.Query().Get("tahun_akhir")

	pengampuRequest := programkegiatan.PengampuSubKegiatanRequest{
		KodeSubKegiatan: kodeSubKegiatan,
		KodeOpd:         kodeOpd,
		TahunAwal:       tahunAwal,
		TahunAkhir:      tahunAkhir,
	}

	pengampuSubkegiatan, err := controller.MatrixRenstraService.FindPengampuSubkegiatan(
		request.Context(),
		pengampuRequest,
	)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Internal server error"

		var validationErrors validator.ValidationErrors

		if errors.As(err, &validationErrors) {
			statusCode = http.StatusBadRequest
			message = err.Error()
		}

		webResponse := web.WebResponse{
			Code:   statusCode,
			Status: http.StatusText(statusCode),
			Data:   message,
		}

		helper.WriteToResponseBodyWstatus(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: http.StatusText(200),
		Data:   pengampuSubkegiatan,
	}
	helper.WriteToResponseBodyWstatus(writer, webResponse)
}
