package controller

import (
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/web"
	"ekak_kabupaten_madiun/model/web/rencanakinerja"
	"ekak_kabupaten_madiun/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
)

type RencanaKinerjaControllerImpl struct {
	rencanaKinerjaService service.RencanaKinerjaService
}

func NewRencanaKinerjaControllerImpl(rencanaKinerjaService service.RencanaKinerjaService) *RencanaKinerjaControllerImpl {
	return &RencanaKinerjaControllerImpl{
		rencanaKinerjaService: rencanaKinerjaService,
	}
}

func (controller *RencanaKinerjaControllerImpl) Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rencanaKinerjaCreateRequest := rencanakinerja.RencanaKinerjaCreateRequest{}
	helper.ReadFromRequestBody(request, &rencanaKinerjaCreateRequest)

	rencanaKinerjaResponse, err := controller.rencanaKinerjaService.Create(request.Context(), rencanaKinerjaCreateRequest)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   400,
			Status: "failed create rencana kinerja",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}
	webResponse := web.WebRencanaKinerjaResponse{
		Code:   http.StatusCreated,
		Status: "success create rencana kinerja",
		Data:   rencanaKinerjaResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) Update(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rencanaKinerjaUpdateRequest := rencanakinerja.RencanaKinerjaUpdateRequest{}
	helper.ReadFromRequestBody(request, &rencanaKinerjaUpdateRequest)

	rencanaKinerjaUpdateRequest.Id = params.ByName("id")

	rencanaKinerjaResponse, err := controller.rencanaKinerjaService.Update(request.Context(), rencanaKinerjaUpdateRequest)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   400,
			Status: "failed update rencana kinerja",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}
	webResponse := web.WebRencanaKinerjaResponse{
		Code:   200,
		Status: "success update rencana kinerja",
		Data:   rencanaKinerjaResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	pegawaiId := params.ByName("pegawai_id")

	query := request.URL.Query()
	kodeOpd := query.Get("kode_opd")
	tahun := query.Get("tahun")

	// Membuat map untuk menyimpan parameter opsional
	filterParams := make(map[string]string)

	if pegawaiId != "" {
		filterParams["pegawai_id"] = pegawaiId
	}
	if kodeOpd != "" {
		filterParams["kode_opd"] = kodeOpd
	}
	if tahun != "" {
		filterParams["tahun"] = tahun
	}

	rencanaKinerjaResponses, err := controller.rencanaKinerjaService.FindAll(request.Context(), pegawaiId, kodeOpd, tahun)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   http.StatusBadRequest,
			Status: "failed get rencana kinerja",
			Data:   nil,
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}
	webResponse := web.WebRencanaKinerjaResponse{
		Code:   http.StatusOK,
		Status: "success get rencana kinerja",
		Data:   rencanaKinerjaResponses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) FindById(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	id := params.ByName("rencana_kinerja_id")
	kodeOPD := request.URL.Query().Get("kode_opd")
	tahun := request.URL.Query().Get("tahun")

	result, err := controller.rencanaKinerjaService.FindById(request.Context(), id, kodeOPD, tahun)
	if err != nil {
		// Handle error
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   404,
			Status: http.StatusText(http.StatusNotFound),
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	// Kirim respons sukses
	webResponse := web.WebRencanaKinerjaResponse{
		Code:   http.StatusOK,
		Status: "success get rencana kinerja",
		Data:   result,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rencanaKinerjaId := params.ByName("id")

	controller.rencanaKinerjaService.Delete(request.Context(), rencanaKinerjaId)
	webResponse := web.WebRencanaKinerjaResponse{
		Code:   200,
		Status: "success delete rencana kinerja",
	}

	helper.WriteToResponseBody(writer, webResponse)
}

// FindAllRencanaKinerja godoc
// @Summary      Sasaran Kinerja Pegawai
// @Description  Mendapatkan daftar rencana kinerja pegawai berdasarkan ID pegawai. Filter opsional: kode_opd dan tahun (query).
// @Tags         Rencana Kinerja
// @Tags         IntegrasiKabMadiun
// @Accept       json
// @Produce      json
// @Param        pegawai_id  path   string  true   "ID Pegawai"
// @Param        kode_opd    query  string  false  "Kode OPD"
// @Param        tahun       query  string  false  "Tahun"
// @Success      200  {object}  web.WebRencanaKinerjaResponse
// @Failure      400  {object}  web.WebRencanaKinerjaResponse
// @Security     BearerAuth
// @Router       /get_rencana_kinerja/pegawai/{pegawai_id} [get]
func (controller *RencanaKinerjaControllerImpl) FindAllRencanaKinerja(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	pegawaiId := params.ByName("pegawai_id")

	query := request.URL.Query()
	kodeOpd := query.Get("kode_opd")
	tahun := query.Get("tahun")

	// Membuat map untuk menyimpan parameter opsional
	filterParams := make(map[string]string)

	if pegawaiId != "" {
		filterParams["pegawai_id"] = pegawaiId
	}
	if kodeOpd != "" {
		filterParams["kode_opd"] = kodeOpd
	}
	if tahun != "" {
		filterParams["tahun"] = tahun
	}

	rencanaKinerjaResponses, err := controller.rencanaKinerjaService.FindAll(request.Context(), pegawaiId, kodeOpd, tahun)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "failed get rencana kinerja",
			Data:   nil,
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "success get rencana kinerja",
		Data:   rencanaKinerjaResponses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) FindAllRincianKak(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rencanaKinerjaId := params.ByName("rencana_kinerja_id")
	pegawaiId := params.ByName("pegawai_id")

	rencanaAksiResponses, err := controller.rencanaKinerjaService.FindAllRincianKak(request.Context(), pegawaiId, rencanaKinerjaId)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   http.StatusBadRequest,
			Status: "failed get rincian kak",
			Data:   nil,
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebRencanaKinerjaResponse{
		Code:   http.StatusOK,
		Status: "success get rincian kak",
		Data:   rencanaAksiResponses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

// func (controller *RencanaKinerjaControllerImpl) FindRekinSasaranOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
// 	pegawaiId := params.ByName("pegawai_id")
// 	tahun := params.ByName("tahun")
// 	kodeOPD := params.ByName("kode_opd")

// 	rencanaKinerjaResponses, err := controller.rencanaKinerjaService.RekinsasaranOpd(request.Context(), pegawaiId, kodeOPD, tahun)
// 	if err != nil {
// 		webResponse := web.WebRencanaKinerjaResponse{
// 			Code:   http.StatusBadRequest,
// 			Status: "failed get rekin sasaran opd",
// 			Data:   err.Error(),
// 		}
// 		helper.WriteToResponseBody(writer, webResponse)
// 		return
// 	}

// 	webResponse := web.WebRencanaKinerjaResponse{
// 		Code:   http.StatusOK,
// 		Status: "success get rekin sasaran opd",
// 		Data:   rencanaKinerjaResponses,
// 	}

// 	helper.WriteToResponseBody(writer, webResponse)
// }

// docs swagger Rencana Kinerja
// @Summary      Create Rekin Level 1
// @Description  Membuat rekin level 1.
// @Tags         Rencana Kinerja
// @Accept       json
// @Produce      json
// @Param        rencana_kinerja_create_request body rencanakinerja.RencanaKinerjaCreateRequest true "Rencana Kinerja Create Request"
// @Success      200  {object}  web.WebRencanaKinerjaResponse{data=rencanakinerja.RencanaKinerjaResponse}
// @Failure      400  {object}  web.WebRencanaKinerjaResponse
// @Security     BearerAuth
// @Router       /rencana_kinerja/create_level1 [post]
func (controller *RencanaKinerjaControllerImpl) CreateRekinLevel1(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rencanaKinerjaCreateRequest := rencanakinerja.RencanaKinerjaCreateRequest{}
	helper.ReadFromRequestBody(request, &rencanaKinerjaCreateRequest)

	rencanaKinerjaResponse, err := controller.rencanaKinerjaService.CreateRekinLevel1(request.Context(), rencanaKinerjaCreateRequest)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   400,
			Status: "failed create rekin level 1",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}
	webResponse := web.WebRencanaKinerjaResponse{
		Code:   http.StatusCreated,
		Status: "success create rekin level 1",
		Data:   rencanaKinerjaResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) UpdateRekinLevel1(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rencanaKinerjaUpdateRequest := rencanakinerja.RencanaKinerjaUpdateRequest{}
	helper.ReadFromRequestBody(request, &rencanaKinerjaUpdateRequest)

	rencanaKinerjaUpdateRequest.Id = params.ByName("id")

	rencanaKinerjaResponse, err := controller.rencanaKinerjaService.UpdateRekinLevel1(request.Context(), rencanaKinerjaUpdateRequest)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   400,
			Status: "failed update rekin level 1",
			Data:   nil,
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}
	webResponse := web.WebRencanaKinerjaResponse{
		Code:   200,
		Status: "success update rekin level 1",
		Data:   rencanaKinerjaResponse,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) FindIdRekinLevel1(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	id := params.ByName("id")
	if id == "" {
		webResponse := web.WebResponse{
			Code:   400,
			Status: "BAD REQUEST",
			Data:   "ID tidak boleh kosong",
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	rencanaKinerjaResponse, err := controller.rencanaKinerjaService.FindIdRekinLevel1(request.Context(), id)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   400,
			Status: "BAD REQUEST",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   rencanaKinerjaResponse,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

// docs swagger Rencana Kinerja
// @Summary      Find All Rekin Level 1
// @Description  Mengambil semua rekin level 1.
// @Tags         Rencana Kinerja
// @Accept       json
// @Produce      json
// @Param        pegawai_id path string true "ID pegawai"
// @Param        kode_opd path string true "Kode OPD"
// @Param        tahun path string true "Tahun"
// @Success      200  {object}  web.WebRencanaKinerjaResponse{data=[]rencanakinerja.RencanaKinerjaLevel1Response}
// @Failure      400  {object}  web.WebRencanaKinerjaResponse
// @Security     BearerAuth
// @Router       /rencanakinerja/pegawai_level_1/{pegawai_id}/{kode_opd}/{tahun} [get]
func (controller *RencanaKinerjaControllerImpl) FindAllRekinLevel1(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	pegawaiId := params.ByName("pegawai_id")
	kodeOpd := params.ByName("kode_opd")
	tahun := params.ByName("tahun")

	// Fallback query string (sama seperti FindAll rekin biasa)
	query := request.URL.Query()
	if pegawaiId == "" || strings.HasPrefix(pegawaiId, ":") {
		pegawaiId = query.Get("pegawai_id")
	}
	if kodeOpd == "" || strings.HasPrefix(kodeOpd, ":") {
		kodeOpd = query.Get("kode_opd")
	}
	if tahun == "" || strings.HasPrefix(tahun, ":") {
		tahun = query.Get("tahun")
	}

	if pegawaiId == "" || kodeOpd == "" || tahun == "" {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   400,
			Status: "BAD REQUEST",
			Data:   "pegawai_id, kode_opd, dan tahun wajib diisi",
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	responses, err := controller.rencanaKinerjaService.FindAllRekinLevel1(request.Context(), pegawaiId, kodeOpd, tahun)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   400,
			Status: "BAD REQUEST",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	if responses == nil {
		responses = make([]rencanakinerja.RencanaKinerjaLevel1Response, 0)
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   responses,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) FindRekinLevel3(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	kodeOpd := params.ByName("kode_opd")
	tahun := params.ByName("tahun")

	rencanaKinerjaResponses, err := controller.rencanaKinerjaService.FindRekinLevel3(request.Context(), kodeOpd, tahun)
	if err != nil {
		webResponse := web.WebRencanaKinerjaResponse{
			Code:   http.StatusBadRequest,
			Status: "failed get rekin level 3",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebRencanaKinerjaResponse{
		Code:   http.StatusOK,
		Status: "success get rekin level 3",
		Data:   rencanaKinerjaResponses,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) FindRekinAtasan(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rekinId := params.ByName("rekin_id")

	rencanaKinerjaResponse, err := controller.rencanaKinerjaService.FindRekinAtasan(request.Context(), rekinId)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "failed get rekin atasan",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "success get rekin atasan",
		Data:   rencanaKinerjaResponse,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) CloneRencanaKinerja(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	rekinId := params.ByName("rekin_id")
	tahunBaru := params.ByName("tahun_tujuan")

	rencanaKinerjaResponse, err := controller.rencanaKinerjaService.CloneRencanaKinerja(request.Context(), rekinId, tahunBaru)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "failed clone rencana kinerja",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "success clone rencana kinerja",
		Data:   rencanaKinerjaResponse,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) CloneRencanaKinerjaByKodeOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	cloneRequest := rencanakinerja.RekinByOpdCloneRequest{}
	helper.ReadFromRequestBody(request, &cloneRequest)

	err := controller.rencanaKinerjaService.CloneRekinByKodeOpdAndTahun(request.Context(), cloneRequest)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusInternalServerError,
			Status: "gagal clone rencana kinerja",
			Data:   err.Error(),
		}
		helper.WriteToResponseBodyWstatus(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "success clone rencana kinerja",
		Data:   "Berhasil clone rencana kinerja dari tahun " + cloneRequest.TahunSumber + " ke tahun " + cloneRequest.TahunTujuan + " untuk OPD " + cloneRequest.KodeOpd,
	}
	helper.WriteToResponseBodyWstatus(writer, webResponse)
}

func (controller *RencanaKinerjaControllerImpl) FindRekinLevel3ByPokinAtasan(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	pokinId := params.ByName("pokinid")
	kodeOpd := params.ByName("kode_opd")
	tahun := params.ByName("tahun")

	pokinIdValid, err := strconv.Atoi(pokinId)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "Pokin Id Tidak Valid",
			Data:   err.Error(),
		}
		helper.WriteToResponseBodyWstatus(writer, webResponse)
		return
	}

	rencanaKinerjaResponses, err := controller.rencanaKinerjaService.FindRekinLevel3ByPokinAtasan(request.Context(), kodeOpd, tahun, pokinIdValid)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "failed get rekin level 3 by pokin id atasan",
			Data:   err.Error(),
		}
		helper.WriteToResponseBodyWstatus(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "success get rekin level 3 by pokin id atasan",
		Data:   rencanaKinerjaResponses,
	}
	helper.WriteToResponseBodyWstatus(writer, webResponse)
}
