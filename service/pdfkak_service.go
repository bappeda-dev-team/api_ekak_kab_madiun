package service

import "context"

type PdfKakService interface {
	CetakPDFKak(ctx context.Context) ([]byte, error)
}