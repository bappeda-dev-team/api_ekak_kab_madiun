package controller

import (
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/web"
	"ekak_kabupaten_madiun/model/web/ikd"
	"ekak_kabupaten_madiun/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
)

type IkdControllerImpl struct {
	IkdService service.IkdService
}

func NewIkdControllerImpl(ikdService service.IkdService) *IkdControllerImpl {
	return &IkdControllerImpl{
		IkdService: ikdService,
	}
}

func (controller *IkdControllerImpl) FindAll(
	writer http.ResponseWriter,
	request *http.Request,
	params httprouter.Params,
) {

	kodeOpd := params.ByName("kode_opd")
	tahun := params.ByName("tahun")
	jenisPeriode := params.ByName("jenis_periode")

	responses, err := controller.IkdService.FindAll(
		request.Context(),
		kodeOpd,
		tahun,
		jenisPeriode,
	)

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
		Status: "OK",
		Data:   responses,
	}

	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *IkdControllerImpl) Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	ikdRequest := []ikd.ProgramOpdTerpilihCreateRequest{}
	helper.ReadFromRequestBody(request, &ikdRequest)

	// TODO: guard jika request invalid
	// return 400 Invalid

	ikkResponse, err := controller.IkdService.Create(request.Context(), ikdRequest)
	if err != nil {
		webResponse := web.WebResponse{
			// TODO: CODE: AMBIL DARI http
			Code: http.StatusInternalServerError,
			// TODO: STATUS: TERJEMAHKAN DARI code
			Status: http.StatusText(http.StatusInternalServerError),
			// TODO: buat nil saja
			Data: err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		// TODO: CODE AMBIL DARI http
		Code:   201,
		Status: "Success Select Program Opd",
		Data:   ikkResponse,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *IkdControllerImpl) Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	ikdId := params.ByName("id")
	id, err := strconv.Atoi(ikdId)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   400,
			Status: "Bad Request",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	err = controller.IkdService.Delete(request.Context(), id)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   500,
			Status: "Internal Server Error",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "Success Deleted Program Opd Terpilih",
		Data:   nil,
	}
	helper.WriteToResponseBody(writer, webResponse)
}
func (controller *IkdControllerImpl) LockProgramOpdTerpilih(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	ikdId := params.ByName("id")
	id, err := strconv.Atoi(ikdId)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   400,
			Status: "Bad Request",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	err = controller.IkdService.LockProgramOpdTerpilih(request.Context(), id)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   500,
			Status: "Internal Server Error",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "Success Lock Program Opd Terpilih",
		Data:   nil,
	}
	helper.WriteToResponseBody(writer, webResponse)
}
func (controller *IkdControllerImpl) UnlockProgramOpdTerpilih(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	ikdId := params.ByName("id")
	id, err := strconv.Atoi(ikdId)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   400,
			Status: "Bad Request",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	err = controller.IkdService.UnlockProgramOpdTerpilih(request.Context(), id)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   500,
			Status: "Internal Server Error",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "Success Unlock Program Opd Terpilih",
		Data:   nil,
	}
	helper.WriteToResponseBody(writer, webResponse)
}

// IKDFindAll godoc
// @Summary      Hierarki IKD (tujuan, sasaran, program)
// @Description  Mengambil hierarki lengkap per OPD: tujuan OPD beserta target periode, sasaran OPD (terhubung lewat id_tujuan_opd), serta program dari cascading pohon kinerja level 4 (via pokin_id pada sasaran) dengan target renstra dari matrix renstra V3. Semua query bersifat opsional; isi sesuai kebutuhan filter.
// @Tags         IKD
// @Accept       json
// @Produce      json
// @Param        kode_opd       query  string  false  "Kode OPD (opsional)"
// @Param        tahun_awal     query  string  false  "Tahun awal periode (opsional)"   example("2024")
// @Param        tahun_akhir    query  string  false  "Tahun akhir periode (opsional)" example("2028")
// @Param        jenis_periode  query  string  false  "Jenis periode, mis. Renstra (opsional)" example("Renstra")
// @Success      200  {object}  web.WebResponse{data=ikd.IKDFindAllResponse}
// @Failure      500  {object}  web.WebResponse
// @Security     BearerAuth
// @Router       /ikd [get]
func (controller *IkdControllerImpl) IKDFindAll(
	writer http.ResponseWriter,
	request *http.Request,
	params httprouter.Params,
) {
	q := request.URL.Query()
	kodeOpd := strings.TrimSpace(q.Get("kode_opd"))
	tahunAwal := strings.TrimSpace(q.Get("tahun_awal"))
	tahunAkhir := strings.TrimSpace(q.Get("tahun_akhir"))
	jenisPeriode := strings.TrimSpace(q.Get("jenis_periode"))

	response, err := controller.IkdService.IKDFindAll(
		request.Context(),
		kodeOpd,
		tahunAwal,
		tahunAkhir,
		jenisPeriode,
	)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   http.StatusInternalServerError,
			Status: "Internal Server Error",
			Data:   err.Error(),
		}
		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "OK",
		Data:   response,
	}
	helper.WriteToResponseBody(writer, webResponse)
}
