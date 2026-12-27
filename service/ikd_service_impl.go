package service

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/domain"
	"ekak_kabupaten_madiun/model/domain/domainmaster"
	"ekak_kabupaten_madiun/model/web/ikd"
	"ekak_kabupaten_madiun/model/web/pohonkinerja"
	"ekak_kabupaten_madiun/model/web/programkegiatan"
	"ekak_kabupaten_madiun/repository"
	"errors"
	"sort"

	"github.com/go-playground/validator/v10"
)

type IkdServiceImpl struct {
	IkdRepository        repository.IkdRepository
	TujuanOpdRepository  repository.TujuanOpdRepository
	SasaranOpdRepository repository.SasaranOpdRepository
	OpdRepository        repository.OpdRepository
	CascadingOpdSvc      CascadingOpdService
	MatrixRenstraSvc     MatrixRenstraService
	DB                   *sql.DB
	Validate             *validator.Validate
}

func NewIkdServiceImpl(
	ikdRepository repository.IkdRepository,
	tujuanOpdRepository repository.TujuanOpdRepository,
	sasaranOpdRepository repository.SasaranOpdRepository,
	opdRepository repository.OpdRepository,
	cascadingOpdSvc CascadingOpdService,
	matrixRenstraSvc MatrixRenstraService,
	db *sql.DB,
	validate *validator.Validate,
) *IkdServiceImpl {
	return &IkdServiceImpl{
		IkdRepository:        ikdRepository,
		TujuanOpdRepository:  tujuanOpdRepository,
		SasaranOpdRepository: sasaranOpdRepository,
		OpdRepository:        opdRepository,
		CascadingOpdSvc:      cascadingOpdSvc,
		MatrixRenstraSvc:     matrixRenstraSvc,
		DB:                   db,
		Validate:             validate,
	}
}

func (service *IkdServiceImpl) FindAll(ctx context.Context, kodeOpd string, tahun string, jenisPeriode string) ([]ikd.IkdResponse, error) {

	tx, err := service.DB.Begin()
	if err != nil {
		return []ikd.IkdResponse{}, err
	}

	defer helper.CommitOrRollback(tx)

	ikdDetails, err := service.IkdRepository.FindAll(ctx, tx, kodeOpd, tahun, jenisPeriode)

	if err != nil {
		return []ikd.IkdResponse{}, err
	}

	var responses []ikd.IkdResponse

	for _, data := range ikdDetails {

		// =========================
		// PELAKSANA
		// =========================
		pelaksanas := make([]ikd.PelaksanaResponse, 0)

		for _, pelaksana := range data.Pelaksana {

			pelaksanas = append(
				pelaksanas,
				ikd.PelaksanaResponse{
					Id:          pelaksana.Id,
					PegawaiId:   pelaksana.PegawaiId,
					Nip:         pelaksana.Nip,
					NamaPegawai: pelaksana.NamaPegawai,
				},
			)
		}

		// =========================
		// SASARAN OPD
		// =========================
		sasaranResponses := make([]ikd.SasaranOpdResponse, 0)

		for _, sasaran := range data.SasaranOpd {

			// =====================
			// INDIKATOR
			// =====================
			indikatorResponses := make([]ikd.IndikatorResponse, 0)

			for _, indikator := range sasaran.Indikator {

				// =================
				// TARGET
				// =================
				targetResponses := make([]ikd.TargetResponse, 0)

				for _, target := range indikator.Target {

					targetResponses = append(
						targetResponses,
						ikd.TargetResponse{
							Id:          target.Id,
							IndikatorId: target.IndikatorId,
							Tahun:       target.Tahun,
							Target:      target.Target,
							Satuan:      target.Satuan,
						},
					)
				}

				indikatorResponses = append(
					indikatorResponses,
					ikd.IndikatorResponse{
						Id:                indikator.Id,
						Indikator:         indikator.Indikator,
						RumusPerhitungan:  indikator.RumusPerhitungan.String,
						SumberData:        indikator.SumberData.String,
						Target:            targetResponses,
					},
				)
			}

			sasaranResponses = append(
				sasaranResponses,
				ikd.SasaranOpdResponse{
					Id:              sasaran.Id,
					IdPohon:         sasaran.IdPohon,
					NamaSasaranOpd:  sasaran.NamaSasaranOpd,
					IdTujuanOpd:     sasaran.IdTujuanOpd,
					NamaTujuanOpd:   sasaran.NamaTujuanOpd,
					TahunAwal:       sasaran.TahunAwal,
					TahunAkhir:      sasaran.TahunAkhir,
					JenisPeriode:    sasaran.JenisPeriode,
					Indikator:       indikatorResponses,
				},
			)
		}

		// =========================
		// PROGRAM OPD
		// =========================
		programResponses := make([]ikd.ProgramOpdResponse, 0)

		for _, program := range data.ProgramOpd {

			programResponses = append(
				programResponses,
				ikd.ProgramOpdResponse{
					Id:          program.Id,
					Parent:      program.Parent,
					NamaProgram: program.NamaProgram,
				},
			)
		}

		// =========================
		// PROGRAM OPD TERPILIH
		// =========================
		programTerpilihResponses := make([]ikd.ProgramOpdTerpilihIkdResponse, 0)

		for _, program := range data.ProgramOpdTerpilih {

			programTerpilihResponses = append(
				programTerpilihResponses,
				ikd.ProgramOpdTerpilihIkdResponse{
					Id:          program.Id,
					TacticalId:          program.TacticalId,
					Parent:      program.Parent,
					NamaProgram: program.NamaProgram,
					IsLocked: program.IsLocked,
				},
			)
		}

		// =========================
		// RESPONSE
		// =========================
		responses = append(
			responses,
			ikd.IkdResponse{
				Id:                     data.Id,
				NamaPohon:              data.NamaPohon,
				Parent:                 data.Parent,
				JenisPohon:             data.JenisPohon,
				LevelPohon:             data.LevelPohon,
				KodeOpd:                data.KodeOpd,
				Keterangan:             data.Keterangan,
				KeteranganCrosscutting: data.KeteranganCrosscutting,
				Tahun:                  data.Tahun,
				Status:                 data.Status,
				IsActive:               data.IsActive,

				Pelaksana:  pelaksanas,
				SasaranOpd: sasaranResponses,
				ProgramOpd: programResponses,
				ProgramOpdTerpilih: programTerpilihResponses,
			},
		)
	}

	if responses == nil {
		responses = make([]ikd.IkdResponse, 0)
	}

	return responses, nil
}

func (service *IkdServiceImpl) Create(ctx context.Context, requests []ikd.ProgramOpdTerpilihCreateRequest) ([]ikd.ProgramOpdTerpilihResponse, error) {

	for _, request := range requests {
		err := service.Validate.Struct(request)
		if err != nil {
			return []ikd.ProgramOpdTerpilihResponse{}, err
		}
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return []ikd.ProgramOpdTerpilihResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	var responses []ikd.ProgramOpdTerpilihResponse

	for _, request := range requests {

		data := domain.ProgramOpdTerpilih{
			PohonKinerjaId: request.PohonKinerjaId,
			ProgramOpdId:   request.ProgramOpdId,
		}

		result, err := service.IkdRepository.Create(ctx, tx, data)
		if err != nil {
			return []ikd.ProgramOpdTerpilihResponse{}, err
		}

		tactical, err := service.IkdRepository.FindPokinById(ctx, tx, result.ProgramOpdId)

		if err != nil {
			return []ikd.ProgramOpdTerpilihResponse{}, err
		}

		response := ikd.ProgramOpdTerpilihResponse{
			Id:          result.Id,
			TacticalId:  result.ProgramOpdId,
			Parent:      result.PohonKinerjaId,
			NamaProgram: tactical.NamaPokin,
		}

		responses = append(responses, response)
	}

	return responses, nil
}

func (service *IkdServiceImpl) Delete(ctx context.Context, id int) error {
	tx, err := service.DB.Begin()
	if err != nil {
		return err
	}
	defer helper.CommitOrRollback(tx)

	// Validasi data exists
	_, err = service.IkdRepository.FindById(ctx, tx, id)
	if err != nil {
		return err
	}

	// Validasi data lock
	err = service.ensureNotLocked(ctx, tx, id)
	if err != nil {
		return err
	}

	return service.IkdRepository.Delete(ctx, tx, id)
}

func (service *IkdServiceImpl) LockProgramOpdTerpilih(ctx context.Context, id int) error {

	tx, err := service.DB.Begin()
	if err != nil {
		return err
	}

	defer helper.CommitOrRollback(tx)

	// Validasi data exists
	_, err = service.IkdRepository.FindById(ctx, tx, id)
	if err != nil {
		return err
	}

	err = service.IkdRepository.LockProgramOpdTerpilih(ctx, tx, id)

	if err != nil {
		return err
	}

	return nil
}

func (service *IkdServiceImpl) UnlockProgramOpdTerpilih(ctx context.Context, id int) error {

	tx, err := service.DB.Begin()
	if err != nil {
		return err
	}

	defer helper.CommitOrRollback(tx)

	// Validasi data exists
	_, err = service.IkdRepository.FindById(ctx, tx, id)
	if err != nil {
		return err
	}

	err = service.IkdRepository.UnlockProgramOpdTerpilih(ctx, tx, id)

	if err != nil {
		return err
	}

	return nil
}

func (service *IkdServiceImpl) ensureNotLocked(ctx context.Context, tx *sql.Tx, id int) error {

	isLocked, err := service.IkdRepository.CheckProgramOpdTerpilihLocked(ctx, tx, id)
	if err != nil {
		return err
	}

	if isLocked {
		return errors.New("program opd terpilih sudah dikunci")
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// IKDFindAll — hierarki lengkap: OPD → tujuan → sasaran → program
// ─────────────────────────────────────────────────────────────────────────────

func (service *IkdServiceImpl) IKDFindAll(
	ctx context.Context,
	kodeOpd, tahunAwal, tahunAkhir, jenisPeriode string,
) ([]ikd.IKDFindAllResponse, error) {

	tx, err := service.DB.Begin()
	if err != nil {
		return nil, err
	}

	tujuanList, err := service.TujuanOpdRepository.FindAllByPeriod(
		ctx, tx, kodeOpd, tahunAwal, tahunAkhir, jenisPeriode, "",
	)
	if err != nil {
		helper.CommitOrRollback(tx)
		return nil, err
	}

	sasaranOpdList, err := service.SasaranOpdRepository.FindSasaranByPeriod(
		ctx, tx, kodeOpd, tahunAwal, tahunAkhir, jenisPeriode, "",
	)
	if err != nil {
		helper.CommitOrRollback(tx)
		return nil, err
	}

	opdMaster, err := service.OpdRepository.FindAll(ctx, tx)
	if err != nil {
		helper.CommitOrRollback(tx)
		return nil, err
	}
	helper.CommitOrRollback(tx)

	tujuanByOpd := ikdGroupTujuanByOpd(tujuanList)
	sasaranByOpd := ikdGroupSasaranByOpd(sasaranOpdList)

	kodeList, namaByKode := ikdResolveOpdCodes(kodeOpd, opdMaster, tujuanByOpd, sasaranByOpd)

	results := make([]ikd.IKDFindAllResponse, 0, len(kodeList))
	for _, kod := range kodeList {
		item := service.ikdBuildHierarchyForOpd(
			ctx, kod, namaByKode[kod],
			tujuanByOpd[kod], sasaranByOpd[kod],
			tahunAwal, tahunAkhir,
		)
		results = append(results, item)
	}

	if results == nil {
		results = []ikd.IKDFindAllResponse{}
	}
	return results, nil
}

func (service *IkdServiceImpl) ikdBuildHierarchyForOpd(
	ctx context.Context,
	kodeOpd, namaOpd string,
	tujuanList []domain.TujuanOpd,
	sasaranOpdList []domain.SasaranOpd,
	tahunAwal, tahunAkhir string,
) ikd.IKDFindAllResponse {

	programByPokinId, namaFromCascading := service.ikdFetchProgramByPokinId(
		ctx, kodeOpd, tahunAwal, tahunAkhir, sasaranOpdList,
	)
	if namaOpd == "" {
		namaOpd = namaFromCascading
	}

	renstraList, _ := service.MatrixRenstraSvc.GetByKodeSubKegiatanVersiKetiga(
		ctx, kodeOpd, tahunAwal, tahunAkhir,
	)
	targetByProgram := ikdBuildTargetByKodeProgram(renstraList)

	sasaranByTujuan := ikdBuildSasaranByTujuanId(sasaranOpdList)

	tujuanResps := make([]ikd.TujuanOpdIKDResp, 0, len(tujuanList))
	for _, tujuan := range tujuanList {
		targetTujuan := ikdTargetFromDomainIndikator(tujuan.Indikator)

		sasaranDetails := sasaranByTujuan[tujuan.Id]
		sasaranResps := make([]ikd.SasaranOpdIKDResp, 0, len(sasaranDetails))

		for _, sas := range sasaranDetails {
			targetSasaran := ikdTargetFromDomainIndikator(sas.Indikator)

			programs := programByPokinId[sas.IdPohon]
			programResps := make([]ikd.ProgramIKDResp, 0, len(programs))
			for _, prog := range programs {
				targets := targetByProgram[prog.KodeProgram]
				if targets == nil {
					targets = []ikd.TargetIKDResp{}
				}
				programResps = append(programResps, ikd.ProgramIKDResp{
					Kode:        prog.KodeProgram,
					KodeOpd:     kodeOpd,
					NamaProgram: prog.NamaProgram,
					Target:      targets,
				})
			}

			sasaranResps = append(sasaranResps, ikd.SasaranOpdIKDResp{
				IdSasaranOpd:  sas.Id,
				SasaranOpd:    sas.NamaSasaranOpd,
				TargetSasaran: targetSasaran,
				Program:       programResps,
			})
		}

		if sasaranResps == nil {
			sasaranResps = []ikd.SasaranOpdIKDResp{}
		}

		tujuanResps = append(tujuanResps, ikd.TujuanOpdIKDResp{
			IdTujuanOpd:     tujuan.Id,
			TujuanOpd:       tujuan.Tujuan,
			TargetTujuanOpd: targetTujuan,
			SasaranOpd:      sasaranResps,
		})
	}

	if tujuanResps == nil {
		tujuanResps = []ikd.TujuanOpdIKDResp{}
	}

	return ikd.IKDFindAllResponse{
		KodeOpd:   kodeOpd,
		NamaOpd:   namaOpd,
		TujuanOpd: tujuanResps,
	}
}

// ikdFetchProgramByPokinId memanggil CascadingOpd.FindAll (per tahun kandidat)
// dan mengagregasi program level strategic — sama seperti buildStrategicCascadingResponse:
// subkegiatan → kegiatan → program di bawah tactical, lalu dirangkum ke strategic Id.
func (service *IkdServiceImpl) ikdFetchProgramByPokinId(
	ctx context.Context,
	kodeOpd, tahunAwal, tahunAkhir string,
	sasaranOpdList []domain.SasaranOpd,
) (map[int][]pohonkinerja.ProgramResponse, string) {

	tahunSet := map[string]struct{}{
		tahunAwal:  {},
		tahunAkhir: {},
	}
	for _, so := range sasaranOpdList {
		if so.TahunPohon != "" {
			tahunSet[so.TahunPohon] = struct{}{}
		}
	}

	merged := make(map[int]map[string]pohonkinerja.ProgramResponse)
	namaOpd := ""

	for tahun := range tahunSet {
		if tahun == "" {
			continue
		}
		cascading, err := service.CascadingOpdSvc.FindAll(ctx, kodeOpd, tahun)
		if err != nil {
			continue
		}
		if namaOpd == "" {
			namaOpd = cascading.NamaOpd
		}
		for pokinId, progs := range ikdBuildProgramByPokinId(cascading) {
			if merged[pokinId] == nil {
				merged[pokinId] = make(map[string]pohonkinerja.ProgramResponse)
			}
			for _, p := range progs {
				if p.KodeProgram == "" {
					continue
				}
				merged[pokinId][p.KodeProgram] = p
			}
		}
	}

	out := make(map[int][]pohonkinerja.ProgramResponse, len(merged))
	for pokinId, byKode := range merged {
		list := make([]pohonkinerja.ProgramResponse, 0, len(byKode))
		for _, p := range byKode {
			list = append(list, p)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].KodeProgram < list[j].KodeProgram })
		out[pokinId] = list
	}
	return out, namaOpd
}

func ikdResolveOpdCodes(
	filterKode string,
	opdMaster []domainmaster.Opd,
	tujuanByOpd map[string][]domain.TujuanOpd,
	sasaranByOpd map[string][]domain.SasaranOpd,
) ([]string, map[string]string) {

	namaByKode := make(map[string]string)
	codeSet := make(map[string]struct{})

	for _, o := range opdMaster {
		namaByKode[o.KodeOpd] = o.NamaOpd
		if filterKode == "" {
			codeSet[o.KodeOpd] = struct{}{}
		}
	}

	if filterKode != "" {
		codeSet[filterKode] = struct{}{}
	}

	for kod := range tujuanByOpd {
		codeSet[kod] = struct{}{}
	}
	for kod := range sasaranByOpd {
		codeSet[kod] = struct{}{}
	}

	kodeList := make([]string, 0, len(codeSet))
	for kod := range codeSet {
		kodeList = append(kodeList, kod)
	}
	sort.Strings(kodeList)
	return kodeList, namaByKode
}

func ikdGroupTujuanByOpd(list []domain.TujuanOpd) map[string][]domain.TujuanOpd {
	out := make(map[string][]domain.TujuanOpd)
	for _, t := range list {
		out[t.KodeOpd] = append(out[t.KodeOpd], t)
	}
	return out
}

func ikdGroupSasaranByOpd(list []domain.SasaranOpd) map[string][]domain.SasaranOpd {
	out := make(map[string][]domain.SasaranOpd)
	for _, s := range list {
		out[s.KodeOpd] = append(out[s.KodeOpd], s)
	}
	return out
}

// ─── helper functions (pakai prefix ikd agar tidak bentrok) ──────────────────

// ikdCollectProgramsFromStrategic mengumpulkan program strategic dari hasil
// CascadingOpd.FindAll: gabungan strategic.Program (agregat tactical) dan
// tactical.Program (dari rantai subkegiatan → kegiatan → program).
func ikdCollectProgramsFromStrategic(
	s pohonkinerja.StrategicCascadingOpdResponse,
) []pohonkinerja.ProgramResponse {
	byKode := make(map[string]pohonkinerja.ProgramResponse)
	add := func(list []pohonkinerja.ProgramResponse) {
		for _, p := range list {
			if p.KodeProgram == "" {
				continue
			}
			byKode[p.KodeProgram] = p
		}
	}
	add(s.Program)
	for _, tact := range s.Tacticals {
		add(tact.Program)
	}
	out := make([]pohonkinerja.ProgramResponse, 0, len(byKode))
	for _, p := range byKode {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].KodeProgram < out[j].KodeProgram })
	return out
}

func ikdBuildProgramByPokinId(
	cascading pohonkinerja.CascadingOpdResponse,
) map[int][]pohonkinerja.ProgramResponse {
	result := make(map[int][]pohonkinerja.ProgramResponse)
	for _, strategic := range cascading.Strategics {
		programs := ikdCollectProgramsFromStrategic(strategic)
		if len(programs) > 0 {
			result[strategic.Id] = programs
		}
	}
	return result
}

// ikdBuildTargetByKodeProgram membuat map kode_program → daftar TargetIKDResp
// dari data Matrix Renstra V3.
func ikdBuildTargetByKodeProgram(
	renstraList []programkegiatan.UrusanDetailV2Response,
) map[string][]ikd.TargetIKDResp {
	result := make(map[string][]ikd.TargetIKDResp)
	for _, urusan := range renstraList {
		for _, u := range urusan.Urusan {
			for _, b := range u.BidangUrusan {
				for _, prog := range b.Program {
					var targets []ikd.TargetIKDResp
					for _, ind := range prog.Indikator {
						for _, t := range ind.Target {
							targets = append(targets, ikd.TargetIKDResp{
								Target: t.Target,
								Satuan: t.Satuan,
								Tahun:  t.Tahun,
							})
						}
					}
					if targets == nil {
						targets = []ikd.TargetIKDResp{}
					}
					result[prog.Kode] = targets
				}
			}
		}
	}
	return result
}

// ikdBuildSasaranByTujuanId meng-flatten semua SasaranOpdDetail dari
// slice SasaranOpd dan mengelompokkannya berdasarkan id_tujuan_opd.
func ikdBuildSasaranByTujuanId(
	sasaranOpdList []domain.SasaranOpd,
) map[int][]domain.SasaranOpdDetail {
	result := make(map[int][]domain.SasaranOpdDetail)
	for _, sasaranOpd := range sasaranOpdList {
		for _, detail := range sasaranOpd.SasaranOpd {
			result[detail.IdTujuanOpd] = append(result[detail.IdTujuanOpd], detail)
		}
	}
	return result
}

// ikdTargetFromDomainIndikator mengekstrak semua Target dari slice Indikator
// domain menjadi slice TargetIKDResp.
func ikdTargetFromDomainIndikator(indikators []domain.Indikator) []ikd.TargetIKDResp {
	targets := make([]ikd.TargetIKDResp, 0)
	for _, ind := range indikators {
		for _, t := range ind.Target {
			targets = append(targets, ikd.TargetIKDResp{
				Target: t.Target,
				Satuan: t.Satuan,
				Tahun:  t.Tahun,
			})
		}
	}
	return targets
}