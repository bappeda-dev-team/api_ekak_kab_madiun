package controller

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

type SasaranOpdController interface {
	FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindById(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	Update(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindByIdPokin(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindIdPokinSasaran(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindByTahun(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindByNipAndOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindSasaranRenstra(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindSasaranRanwal(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindSasaranRankhir(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	CreateIndikatorRanwal(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	CreateIndikatorRankhir(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UpdateIndikatorRanwal(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UpdateIndikatorRankhir(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	DeleteIndikatorTargetRenja(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindSasaranPenetapan(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	CreateIndikatorPenetapan(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UpdateIndikatorPenetapan(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	HideSasaranOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UnhideSasaranOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	// TARGET
	CreateTargetRankhirOpdLayer(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UpdateTargetRankhirOpdLayer(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	DeleteTargetRankhirOpdLayer(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	CreateTargetPenetapanOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UpdateTargetPenetapanOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	DeleteTargetPenetapanOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	// Lock / Unlock penetapan sasaran OPD
	LockSasaranOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	UnlockSasaranOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	IsSasaranOpdLocked(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
	FindAllLockSasaranOpd(writer http.ResponseWriter, request *http.Request, params httprouter.Params)
}
