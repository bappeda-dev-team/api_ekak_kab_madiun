package tujuanopd

import "encoding/json"

type TujuanOpdResponse struct {
	Id               int                 `json:"id_tujuan_opd"`
	KodeBidangUrusan string              `json:"kode_bidang_urusan,omitempty"`
	NamaBidangUrusan string              `json:"nama_bidang_urusan,omitempty"`
	KodeOpd          string              `json:"kode_opd,omitempty"`
	NamaOpd          string              `json:"nama_opd,omitempty"`
	Tujuan           string              `json:"tujuan,omitempty"`
	RumusPerhitungan string              `json:"rumus_perhitungan,omitempty"`
	SumberData       string              `json:"sumber_data,omitempty"`
	TahunAwal        string              `json:"tahun_awal,omitempty"`
	TahunAkhir       string              `json:"tahun_akhir,omitempty"`
	JenisPeriode     string              `json:"jenis_periode,omitempty"`
	Periode          PeriodeResponse     `json:"-"`
	Indikator        []IndikatorResponse `json:"indikator"`
	// IsLocked         bool                `json:"is_locked"`
	JenisPenetapan string `json:"jenis_penetapan"`
}

type IndikatorResponse struct {
	Id                  string `json:"id"`
	KodeIndikator       string `json:"kode_indikator"`
	IdTujuanOpd         int    `json:"id_tujuan_opd"`
	NamaIndikator       string `json:"indikator"`
	RumusPerhitungan    string `json:"rumus_perhitungan"`
	SumberData          string `json:"sumber_data"`
	Jenis               string `json:"jenis"`
	DefinisiOperasional string `json:"definisi_operasional"`
	SumberJenis         string `json:"sumber_jenis,omitempty"`
	TipeRealisasi       string `json:"tipe_realisasi"`
	JenisRealisasi      string `json:"jenis_realisasi"`

	// Diisi untuk renstra / ranwal (single-slot)
	Target []TargetResponse `json:"target,omitempty"`

	// Dual-slot rankhir: target_ranwal + target_rankhir
	TargetRanwal  []TargetResponse `json:"target_ranwal,omitempty"`
	TargetRankhir []TargetResponse `json:"target_rankhir,omitempty"`

	// Dual-slot penetapan: target_rankhir + target_penetapan
	TargetPenetapan []TargetResponse `json:"target_penetapan,omitempty"`

	// Legacy compare field
	TargetRenstra []TargetResponse `json:"target_renstra,omitempty"`
}

type TargetResponse struct {
	Id              string `json:"id"`
	IndikatorId     string `json:"indikator_id"`
	Tahun           string `json:"tahun"`
	TargetIndikator string `json:"target"`
	SatuanIndikator string `json:"satuan"`
	Jenis           string `json:"jenis"`
}

type PeriodeResponse struct {
	Id           int    `json:"id"`
	TahunAwal    string `json:"tahun_awal"`
	TahunAkhir   string `json:"tahun_akhir"`
	JenisPeriode string `json:"jenis_periode"`
}

type TujuanOpdwithBidangUrusanResponse struct {
	KodeUrusan       string `json:"kode_urusan"`
	Urusan           string `json:"urusan"`
	KodeBidangUrusan string `json:"kode_bidang_urusan"`
	NamaBidangUrusan string `json:"nama_bidang_urusan"`
	KodeOpd          string `json:"kode_opd"`
	NamaOpd          string `json:"nama_opd"`
	// IsLock           bool                `json:"is_lock"`
	TujuanOpd []TujuanOpdResponse `json:"tujuan_opd"`
}

func (t TujuanOpdResponse) MarshalJSON() ([]byte, error) {
	type Alias TujuanOpdResponse // Hindari recursive MarshalJSON

	// Buat struct sementara
	out := &struct {
		*Alias
		Periode *PeriodeResponse `json:"periode,omitempty"`
	}{
		Alias: (*Alias)(&t),
	}

	// Hanya set Periode jika tidak kosong
	if t.Periode != (PeriodeResponse{}) {
		out.Periode = &t.Periode
	}

	return json.Marshal(out)
}

type TujuanOpdPenetapanResponse struct {
	KodeUrusan       string              `json:"kode_urusan"`
	Urusan           string              `json:"urusan"`
	KodeBidangUrusan string              `json:"kode_bidang_urusan"`
	NamaBidangUrusan string              `json:"nama_bidang_urusan"`
	KodeOpd          string              `json:"kode_opd"`
	NamaOpd          string              `json:"nama_opd"`
	IsLock           bool                `json:"is_lock"`
	TujuanOpd        []TujuanOpdResponse `json:"tujuan_opd"`
}
