package repository

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/model/domain"
)

type PptkRepository interface {
	Create(ctx context.Context, tx *sql.Tx, pptk domain.Pptk) (domain.Pptk, error)
	Update(ctx context.Context, tx *sql.Tx, pptk domain.Pptk) (domain.Pptk, error)
	Delete(ctx context.Context, tx *sql.Tx, id int) error
	FindById(ctx context.Context, tx *sql.Tx, id int) (domain.Pptk, error)
	FindAll(ctx context.Context, tx *sql.Tx, kodeSubkegiatan string, kodeOpd string, tahun string) ([]domain.Pptk, error)
	KandidatPptkOpd(ctx context.Context, tx *sql.Tx, kodeOpd string, tahun string) ([]domain.KandidatPptk, error)
	FindAllByNip(ctx context.Context, tx *sql.Tx, kodeSubkegiatan string, pegawaiId string, tahun string) ([]domain.Pptk, error)
	KandidatPptkPegawai(ctx context.Context, tx *sql.Tx, pegawaiId string, tahun string) ([]domain.KandidatPptk, error)
	KandidatAtasanPptk(ctx context.Context, tx *sql.Tx, kodeOpd string, nipBawahan string) (*domain.KandidatAtasanPptk, error)
	FindPptkAktif(ctx context.Context, tx *sql.Tx, kodeSubkegiatan string, kodeOpd string, tahun int) (domain.Pptk, error)
	KandidatAtasanPptkByPokin(ctx context.Context, tx *sql.Tx, pokinId int) ([]domain.KandidatAtasanPptk, error)
}
