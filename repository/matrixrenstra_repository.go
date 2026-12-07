package repository

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/model/domain"
)

type MatrixRenstraRepository interface {
	GetByKodeSubKegiatan(ctx context.Context, tx *sql.Tx, kodeOpd, tahunAwal, tahunAkhir string) ([]domain.SubKegiatanQuery, error)
	GetHierarchyAndPagu(ctx context.Context, tx *sql.Tx, kodeOpd, tahunAwal, tahunAkhir string) ([]domain.SubKegiatanQuery, error)
	FindIndikatorRenstraPeriod(ctx context.Context, tx *sql.Tx, kodeOpd, tahunAwal, tahunAkhir string) ([]domain.Indikator, error)
	// FindMasterIndikatorProgram — digunakan oleh V3: indikator program dari tb_master_indikator_program_kegiatan
	// dengan target dari tb_target_program_kegiatan (filter kode_opd + tahun BETWEEN tahunAwal AND tahunAkhir).
	FindMasterIndikatorProgram(ctx context.Context, tx *sql.Tx, kodeOpd, tahunAwal, tahunAkhir string) ([]domain.Indikator, error)
	FindTargetByIndikatorIdAndTahun(ctx context.Context, tx *sql.Tx, indikatorId, tahun string) (domain.Target, error)
	UpsertIndikator(ctx context.Context, tx *sql.Tx, indikator domain.Indikator) error
	UpdateIndikatorRenstra(ctx context.Context, tx *sql.Tx, kodeIndikator, indikator string) error
	UpsertTarget(ctx context.Context, tx *sql.Tx, target domain.Target) error
	FindIndikatorByKodeIndikator(ctx context.Context, tx *sql.Tx, kodeIndikator string) (domain.Indikator, error)
	CountKodeIndikatorByPrefix(ctx context.Context, tx *sql.Tx, prefix string) (int, error)
	DeleteIndikator(ctx context.Context, tx *sql.Tx, kodeIndikator string) error
	DeleteTargetByIndikatorId(ctx context.Context, tx *sql.Tx, indikatorId string) error
	UpsertAnggaran(ctx context.Context, tx *sql.Tx, kodeSubkegiatan, kodeOpd, tahun string, pagu int64) error
	DeleteIndicatorsExcept(ctx context.Context, tx *sql.Tx, kode, kodeOpd, tahun string, keepList []string) error
	FindIndikatorRenstra(ctx context.Context, tx *sql.Tx, kodeOpd string, tahunAwal string, tahunAkhir string) ([]domain.Indikator, error)
	FindIndikatorLama(ctx context.Context, tx *sql.Tx, kodeOpd string, tahunAwal string, tahunAkhir string) ([]domain.Indikator, error)
	FindIndikatorMasterPeriod(ctx context.Context, tx *sql.Tx, kodes []string) ([]domain.Indikator, error)
	GetPengampuSubkegiatan(ctx context.Context, db *sql.DB, kodeSub, kodeOpd, tahunAwal, tahunAkhir string) ([]domain.RencanaKinerja, error)
}
