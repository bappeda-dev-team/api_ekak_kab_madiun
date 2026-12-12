package domain

type SasaranPemda struct {
	Id              int
	TujuanPemdaId   int
	TujuanPemdaText string
	SubtemaId       int
	NamaSubtema     string
	TematikId       int
	NamaTematik     string
	TahunPokin      string
	IsActive        bool
	SasaranPemda    string
	JenisPohon      string
	PeriodeId       int
	TahunAwal       string
	TahunAkhir      string
	JenisPeriode    string
	Periode         Periode
	Indikator       []IndikatorPemda
}
type SasaranPemdaWithPokin struct {
	SubtematikId        int
	JenisPohon          string
	LevelPohon          int
	IsActive            bool
	TematikId           int
	NamaTematik         string
	NamaSubtematik      string
	IdsasaranPemda      int
	SasaranPemda        string
	Keterangan          string
	IndikatorSubtematik []IndikatorPemda
	SasaranPemdaList    []SasaranPemda
}
