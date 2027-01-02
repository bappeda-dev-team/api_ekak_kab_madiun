package controller

import (
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/web"
	"ekak_kabupaten_madiun/service"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type PdfKakControllerImpl struct {
	PdfKakService service.PdfKakService
}

func NewPdfKakControllerImpl(pdfkakService service.PdfKakService) *PdfKakControllerImpl {
	return &PdfKakControllerImpl{
		PdfKakService: pdfkakService,
	}
}

// func (controller *PdfKakControllerImpl) CetakPDFKak(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

// 	pdfBytes, err := controller.PdfKakService.CetakPDFKak(request.Context())
// 	if err != nil {
// 		helper.WriteToResponseBody(writer, web.WebResponse{
// 			Code:   http.StatusInternalServerError,
// 			Status: "INTERNAL SERVER ERROR",
// 			Data:   err.Error(),
// 		})
// 		return
// 	}

// 	writer.Header().Set("Content-Type", "application/pdf")
// 	writer.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="laporan-kak.pdf"`))

// 	writer.WriteHeader(http.StatusOK)
// 	_, err = writer.Write(pdfBytes)
// }


func (controller *PdfKakControllerImpl) CetakPDFKak(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {

	rencanaKinerjaId := params.ByName("rencanaKinerjaId")
	pegawaiId := params.ByName("pegawaiId")

	pdfBytes, err := controller.PdfKakService.CetakPDFKak(request.Context(), pegawaiId, rencanaKinerjaId)
	if err != nil {
		helper.WriteToResponseBody(writer, web.WebResponse{
			Code:   http.StatusInternalServerError,
			Status: "INTERNAL SERVER ERROR",
			Data:   err.Error(),
		})
		return
	}

	writer.Header().Set("Content-Type", "application/pdf")
	writer.Header().Set("Content-Disposition", `inline; filename="laporan-kak.pdf"`)

	writer.WriteHeader(http.StatusOK)
	_, err = writer.Write(pdfBytes)
}
