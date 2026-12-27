package controller

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type IkdController interface {
	FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	LockProgramOpdTerpilih(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UnlockProgramOpdTerpilih(writer http.ResponseWriter, request *http.Request, params httprouter.Params)

	// IKDFindAll — hierarki lengkap OPD → tujuan → sasaran → program
	// Query params: kode_opd, tahun_awal, tahun_akhir, jenis_periode
	IKDFindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
}