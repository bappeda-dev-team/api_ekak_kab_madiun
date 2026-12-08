package repository

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/model/domain"
)

type IkuRepository interface {
	FindAll(ctx context.Context, tx *sql.Tx, tahunAwal string, tahunAkhir string, jenisPeriode string) ([]domain.Indikator, error)
	FindAllIkuOpd(ctx context.Context, tx *sql.Tx, kodeOpd string, tahunAwal string, tahunAkhir string, jenisPeriode string) ([]domain.Indikator, error)
	FindAllIkuOpdOld(ctx context.Context, tx *sql.Tx, kodeOpd string, tahunAwal string, tahunAkhir string) ([]domain.Indikator, error)
	UpdateIkuActive(ctx context.Context, tx *sql.Tx, indikatorId string, ikuActive bool) (int64, error)
	UpdateIkuOpdActive(ctx context.Context, tx *sql.Tx, indikatorId string, ikuActive bool) (int64, error)
	FindAllIkuRenja(ctx context.Context, tx *sql.Tx, kodeOpd string, tahun string, jenisPeriode string, jenisIndikator string) ([]domain.Indikator, error)

	// v2 — filter berdasarkan tematik.tahun (bukan range periode)
	// jenisTarget: "renstra" | "ranwal" | "rankhir" | "penetapan"
	FindAllPemdaByTematikTahun(ctx context.Context, tx *sql.Tx, tahun, jenisPeriode, jenisTarget string) ([]domain.Indikator, error)
	FindTargetByJenisTargetAndKodeIndikators(ctx context.Context, tx *sql.Tx, tahun, jenisTarget string, kodeIndikators []string) (map[string][]domain.Target, error)
}
