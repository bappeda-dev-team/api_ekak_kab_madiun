package service

import "context"

type PdfKakService interface {
	CetakPDFKak(ctx context.Context, pegawaiId string, rencanaKinerjaId string) ([]byte, error)
}