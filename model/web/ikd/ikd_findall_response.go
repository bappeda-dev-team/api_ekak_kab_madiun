package ikd

// IKDFindAllResponse — satu perangkat daerah dalam daftar hasil IKDFindAll.
type IKDFindAllResponse struct {
	KodeOpd   string              `json:"kode_opd"`
	NamaOpd   string              `json:"nama_opd"`
	TujuanOpd []TujuanOpdIKDResp `json:"tujuan_opd"`
}

// TujuanOpdIKDResp — satu tujuan OPD beserta target dan sasaran di bawahnya.
type TujuanOpdIKDResp struct {
	IdTujuanOpd     int                 `json:"id_tujuan_opd"`
	TujuanOpd       string              `json:"tujuan_opd"`
	TargetTujuanOpd []TargetIKDResp     `json:"target_tujuan_opd"`
	SasaranOpd      []SasaranOpdIKDResp `json:"sasaran_opd"`
}

// SasaranOpdIKDResp — satu sasaran OPD beserta target dan program di bawahnya.
// Sasaran dihubungkan ke tujuan via id_tujuan_opd dan ke pohon kinerja via pokin_id.
// Jika pokin_id merupakan node level 4 pada cascading tree, maka program akan diisi.
type SasaranOpdIKDResp struct {
	IdSasaranOpd  int               `json:"id_sasaran_opd"`
	SasaranOpd    string            `json:"sasaran_opd"`
	TargetSasaran []TargetIKDResp   `json:"target_sasaran"`
	Program       []ProgramIKDResp  `json:"program"`
}

// ProgramIKDResp — satu program beserta target renstra-nya.
// Target diambil dari indikator level program pada Matrix Renstra V3
// (tb_master_indikator_program_kegiatan + tb_target_program_kegiatan).
type ProgramIKDResp struct {
	Kode        string          `json:"kode"`
	KodeOpd     string          `json:"kode_opd"`
	NamaProgram string          `json:"nama_program"`
	Target      []TargetIKDResp `json:"target"`
}

// TargetIKDResp — satu nilai target (target, satuan, tahun).
type TargetIKDResp struct {
	Target string `json:"target"`
	Satuan string `json:"satuan"`
	Tahun  string `json:"tahun"`
}
