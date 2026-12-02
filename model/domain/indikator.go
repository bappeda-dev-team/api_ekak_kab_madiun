package domain

import (
	"database/sql"
	"time"
)

type Indikator struct {
	Id                  string
	IdMaster            int
	PokinId             string
	ProgramId           string
	RencanaKinerjaId    string
	KegiatanId          string
	SubKegiatanId       string
	TujuanOpdId         int
	TujuanPemdaId       int
	SasaranPemdaId      int
	SasaranOpdId        int
	Indikator           string
	Tahun               string
	CloneFrom           string
	Sumber              string
	ParentId            int
	ParentOpdId         string
	AsalIku             string
	ParentName          string
	CreatedAt           time.Time
	TahunAwal           string
	TahunAkhir          string
	JenisPeriode        string
	Target              []Target
	TargetRenstra       []Target
	RencanaKinerja      RencanaKinerja
	RumusPerhitungan    sql.NullString
	SumberData          sql.NullString
	IsActive            bool
	Kode                string
	KodeOpd             string
	PaguAnggaran        int64
	IkuActive           bool
	Jenis               string
	DefinisiOperasional sql.NullString
	KodeIndikator       string
	IsHide              bool
	TipeRealisasi       sql.NullString
	JenisRealisasi      sql.NullString
}
type IndikatorPemda struct {
	Id                  int
	TujuanPemdaId       int
	SasaranPemdaId      int
	KodeIndikator       string
	Indikator           sql.NullString
	Tahun               string
	Target              []TargetPemda
	RumusPerhitungan    sql.NullString
	SumberData          sql.NullString
	IsActive            bool
	Jenis               string
	DefinisiOperasional sql.NullString
	TipeRealisasi       string
	JenisRealisasi      string
}
