package service

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/internal"
	"ekak_kabupaten_madiun/model/domain"
	"ekak_kabupaten_madiun/model/web/opdmaster"
	"ekak_kabupaten_madiun/model/web/pegawai"
	"ekak_kabupaten_madiun/model/web/pkopd"
	"ekak_kabupaten_madiun/model/web/rencanakinerja"
	"ekak_kabupaten_madiun/repository"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

type PkServiceImpl struct {
	pkRepository                 repository.PkRepository
	pegawaiService               PegawaiService
	rekinService                 RencanaKinerjaService
	opdService                   OpdService
	strukturOrganisasiRepository repository.StrukturOrganisasiRepository
	penetapanClient              internal.PenetapanClient
	Validate                     *validator.Validate
	DB                           *sql.DB
}

func NewPkServiceImpl(
	pkRepository repository.PkRepository,
	pegawaiService PegawaiService,
	rekinService RencanaKinerjaService,
	opdService OpdService,
	strukturOrganisasiRepository repository.StrukturOrganisasiRepository,
	penetapanClient internal.PenetapanClient,
	validate *validator.Validate,
	DB *sql.DB,
) *PkServiceImpl {
	return &PkServiceImpl{
		pkRepository:                 pkRepository,
		pegawaiService:               pegawaiService,
		rekinService:                 rekinService,
		opdService:                   opdService,
		strukturOrganisasiRepository: strukturOrganisasiRepository,
		penetapanClient:              penetapanClient,
		Validate:                     validate,
		DB:                           DB,
	}
}

func (service *PkServiceImpl) FindByKodeOpdTahun(ctx context.Context, kodeOpd string, tahun int) (pkopd.PkOpdResponse, error) {
	log.Printf("[INFO] PK OPD FIND BY KODE OPD TAHUN")
	tx, err := service.DB.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		return pkopd.PkOpdResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	// cek opd dulu
	opd, err := service.opdService.FindByKodeOpd(ctx, kodeOpd)
	if err != nil {
		log.Printf("[ERROR] Find OPD by kodeOpd: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("OPD TIDAK DITEMUKAN")
	}
	// base info nama opd dan kepala opd
	namaOpd := opd.NamaOpd
	kepalaOpd := opd.NamaKepalaOpd
	nipKepalaOpd := opd.NIPKepalaOpd
	// end check opd

	// all pegawai in opd
	pegawais, err := service.pegawaiService.FindAll(ctx, kodeOpd, "")
	if err != nil {
		log.Printf("[ERROR] Find Pegawai kodeOpd: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("terjadi kesalahan sistem")
	}
	// find role pegawai
	pegawaiIds := []string{}
	for _, peg := range pegawais {
		pegawaiIds = append(pegawaiIds, peg.Nip)
	}
	rolePegawai, err := service.pegawaiService.FindRolePegawais(ctx, pegawaiIds)
	if err != nil {
		log.Printf("[ERROR] pegawaiService.FindRolePegawais: %v", err)
	}
	pegawaiIsLock, err := service.pkRepository.FindPkTerkunciByKodeOpdTahun(ctx, tx, kodeOpd, tahun)
	if err != nil {
		log.Printf("[ERROR] Find PK Terkunci: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("terjadi kesalahan sistem")
	}
	// rekin in opd by tahun
	// filter params
	filterParams := domain.FilterParams{
		"kode_opd": kodeOpd,
		"tahun":    strconv.Itoa(tahun),
	}

	rekins, err := service.rekinService.FindByFilter(ctx, filterParams)
	if err != nil {
		log.Printf("[ERROR] Find Rekin by kodeOpd and tahun: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("terjadi kesalahan sistem")
	}
	rekinIds := make([]string, 0, len(rekins))
	for _, rk := range rekins {
		rekinIds = append(rekinIds, rk.Id)
	}

	// List Sasaran Pemda untuk level 4 atau kepala opd
	// beserta nama dan nik / nip kepala daerah
	// di setting di master lembaga
	var sasaranPemdaResponses []pkopd.SasaranPemdaPk
	sasaranPemda, err := service.pkRepository.FindSasaranPemdaByTahun(ctx, tx, tahun)
	if err != nil {
		log.Printf("[WARN] Sasaran OPD gagal di-load: %v", err)
	} else {
		sasaranPemdaResponses = toSasaranPemdaResponse(sasaranPemda)
	}
	sasaranPemdaById := make(map[string]rencanakinerja.RencanaKinerjaResponse)
	kepalaPemdaByNip := make(map[string]pegawai.PegawaiResponse)
	for _, sp := range sasaranPemda {
		idSasaranPemda := strconv.Itoa(sp.SasaranPemdaId)
		sasaranPemdaById[idSasaranPemda] =
			rencanakinerja.RencanaKinerjaResponse{
				Id:                 idSasaranPemda,
				NamaRencanaKinerja: sp.SasaranPemda,
				PegawaiId:          sp.NipKepalaPemda,
				NamaPegawai:        sp.NamaKepalaPemda,
			}
		// Nama jabatan kepala daerah dibuat default Kepala Daerah
		// bisa disetting super_admin di master_lembaga
		var namaJabatanKepalaDaerah string
		if sp.JabatanKepalaPemda == "" {
			namaJabatanKepalaDaerah = "Kepala Daerah"
		} else {
			namaJabatanKepalaDaerah = sp.JabatanKepalaPemda
		}
		kepalaPemdaByNip[sp.NipKepalaPemda] =
			pegawai.PegawaiResponse{
				NamaPegawai: sp.NamaKepalaPemda,
				NamaJabatan: namaJabatanKepalaDaerah,
			}
	}

	// find subkegiatan by rekin id
	// [rekinId] = { namaSub: ..., kodeSub: ...}
	rekinSubkegiatan, err := service.pkRepository.FindSubkegiatanByKodeOpdTahunRekinIds(ctx, tx, kodeOpd, tahun, rekinIds)
	if err != nil {
		log.Printf("[ERROR] rekinSubkegiatan: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("terjadi kesalahan sistem")
	}

	// data struktur untuk penyusunan
	// lookup pegawai by nip untuk susun nama atasan
	pegawaiByNip := make(map[string]pegawai.PegawaiResponse)

	// pegawaiId = nip
	rekinByPegawaiId := make(map[string][]rencanakinerja.RencanaKinerjaResponse)
	// agar jika tidak ada rekin, bisa empty
	for _, peg := range pegawais {
		pegawaiByNip[peg.Nip] = peg
		rekinByPegawaiId[peg.Nip] = []rencanakinerja.RencanaKinerjaResponse{}
	}
	rekinById := make(map[string]rencanakinerja.RencanaKinerjaResponse)
	for _, rekin := range rekins {
		rekinById[rekin.Id] = rekin
		pegawaiId := rekin.PegawaiId // nip

		// skip kalau pegawai tidak ada (defensive)
		if _, exists := rekinByPegawaiId[pegawaiId]; !exists {
			continue
		}

		rekinByPegawaiId[pegawaiId] = append(
			rekinByPegawaiId[pegawaiId],
			rencanakinerja.RencanaKinerjaResponse{
				Id:                 rekin.Id,
				IdPohon:            rekin.IdPohon,
				IdParentPohon:      rekin.IdParentPohon,
				LevelPohon:         rekin.LevelPohon,
				NamaRencanaKinerja: rekin.NamaRencanaKinerja,
				NamaPegawai:        rekin.NamaPegawai,
				PegawaiId:          rekin.PegawaiId,
				Indikator:          rekin.Indikator,
			},
		)
	}
	// candidates atasan
	listAtasanByPegawaiId := buildAtasanMap(rekins)
	// pk yang sudah tersimpan di opd dan tahun
	// grouping by level
	pkOpds, err := service.pkRepository.FindByKodeOpdTahun(ctx, tx, kodeOpd, tahun)
	if err != nil {
		log.Printf("[ERROR] Find PK OPD by kodeOpd and tahun: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("terjadi kesalahan sistem")
	}

	// atasan by pegawai
	// grouped by id pegawai (nip)
	atasans, err := service.strukturOrganisasiRepository.AtasanBawahanByKodeOpdTahun(ctx, tx, kodeOpd, tahun)
	if err != nil {
		log.Printf("[ERROR] Find Struktur Organisasi: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("terjadi kesalahan sistem")
	}

	// processing DTO
	// merge pegawais dan rekins
	pkByRekinPemilik := make(map[string]domain.PkOpd)

	for _, pkList := range pkOpds {
		for _, pk := range pkList {
			if pk.IdRekinPemilikPk != "" {
				pkByRekinPemilik[pk.IdRekinPemilikPk] = pk
			}
		}
	}
	// DTO PK yang sudah pilih rekin atasan
	// level -> nip -> pegawai node
	pkByLevel := make(map[int]map[string]*pkopd.PkPegawai)
	// mapping item by level
	// idRekinAtasan => [ ItemPk ]
	itemLevel3 := make(map[string][]domain.AllItemPk)

	// de duplicate kode subkegiatan ganda di rencana kinerja
	seenSub := make(map[string]struct{})
	for _, rekin := range rekins {
		level := rekin.LevelPohon
		nip := rekin.PegawaiId
		nama := rekin.NamaPegawai
		nipAtasan := atasans[nip]
		namaAtasan := ""
		jabatanAtasan := ""

		if nipAtasan != "" {
			if kaPem, ok := kepalaPemdaByNip[nipAtasan]; ok && level == 4 {
				namaAtasan = kaPem.NamaPegawai
				jabatanAtasan = kaPem.NamaJabatan
			}
			if peg, ok := pegawaiByNip[nipAtasan]; ok {
				namaAtasan = peg.NamaPegawai
				jabatanAtasan = peg.NamaJabatan
			}
		}

		// init level jika belum ada
		if _, ok := pkByLevel[level]; !ok {
			pkByLevel[level] = make(map[string]*pkopd.PkPegawai)
		}

		// data pegawai
		jabatanPegawai := pegawaiByNip[nip].NamaJabatan

		// atasan pegawai

		var candidateAtasans []pkopd.AtasanCandidate
		if level == 4 {
			candidateAtasans = resolveLevel4Candidates(
				rekin,
				rekins,
				sasaranPemda,
				jabatanPegawai,
				pegawaiByNip,
			)
		} else {
			candidateAtasans = listAtasanByPegawaiId[rekin.PegawaiId]
		}
		// init pegawai jika belum ada
		// input atasan sekalian kalau ada
		if _, ok := pkByLevel[level][nip]; !ok {
			pkByLevel[level][nip] = &pkopd.PkPegawai{
				NipAtasan:      nipAtasan,
				NamaAtasan:     namaAtasan,
				JabatanAtasan:  jabatanAtasan,
				Nip:            nip,
				Nama:           nama,
				JabatanPegawai: jabatanPegawai,
				Pks:            []pkopd.PkAsn{},
				LevelPk:        level,
				JenisItem:      translateJenisItem(level),
				Item:           []pkopd.ItemPk{},
				// Untuk jumlah pagu
				TotalPagu:        0,
				Roles:            rolePegawai[nip],
				AtasanCandidates: candidateAtasans,
				PkTerkunci:       pegawaiIsLock[nip],
			}
		}

		indikatorMap := make(map[string]*pkopd.IndikatorPk)

		for _, ind := range rekin.Indikator {

			if _, ok := indikatorMap[ind.Id]; !ok {
				indikatorMap[ind.Id] = &pkopd.IndikatorPk{
					IdRekin:     ind.RencanaKinerjaId,
					IdIndikator: ind.Id,
					Indikator:   ind.NamaIndikator,
					Targets:     []pkopd.TargetIndPk{},
				}
			}

			indikatorNode := indikatorMap[ind.Id]

			existingTargets := make(map[string]struct{})
			for _, t := range indikatorNode.Targets {
				existingTargets[t.IdTarget] = struct{}{}
			}

			for _, tar := range ind.Target {

				if _, exists := existingTargets[tar.Id]; exists {
					continue
				}

				indikatorNode.Targets = append(
					indikatorNode.Targets,
					pkopd.TargetIndPk{
						IdIndikator: tar.IndikatorId,
						IdTarget:    tar.Id,
						Target:      tar.TargetIndikator,
						Satuan:      tar.SatuanIndikator,
					},
				)

				existingTargets[tar.Id] = struct{}{}
			}
		}
		indikatorPk := make([]pkopd.IndikatorPk, 0, len(indikatorMap))

		for _, ind := range indikatorMap {
			indikatorPk = append(indikatorPk, *ind)
		}

		// default PK (BELUM ADA)
		pkAsn := pkopd.PkAsn{
			Id:               "",
			IdPohon:          rekin.IdPohon,
			IdParentPohon:    rekin.IdParentPohon,
			KodeOpd:          rekin.KodeOpd.KodeOpd,
			NamaOpd:          rekin.KodeOpd.NamaOpd,
			LevelPk:          rekin.LevelPohon,
			IdRekinPemilikPk: rekin.Id,
			RekinPemilikPk:   rekin.NamaRencanaKinerja,
			NipPemilikPk:     rekin.PegawaiId,
			NamaPemilikPk:    rekin.NamaPegawai,
			Tahun:            tahun,
			Indikators:       indikatorPk,
		}

		// enrich dari PK jika ada
		if pk, ok := pkByRekinPemilik[rekin.Id]; ok {
			pkAsn.Id = pk.Id
			pkAsn.NipAtasan = pk.NipAtasan
			pkAsn.NamaAtasan = pk.NamaAtasan
			pkAsn.IdRekinAtasan = pk.IdRekinAtasan
			pkAsn.Keterangan = pk.Keterangan

			// Khusus untuk level 4 ambil sasaran atasan dari sasaran pemda
			if rPemda, ok := sasaranPemdaById[pk.IdRekinAtasan]; ok && pkAsn.LevelPk == 4 {
				pkAsn.RekinAtasan = rPemda.NamaRencanaKinerja
			}

			if rAtasan, ok := rekinById[pk.IdRekinAtasan]; ok {
				pkAsn.RekinAtasan = rAtasan.NamaRencanaKinerja

				// tambahkan itemLevel3 di key by idRekinAtasan
				if level == 6 {
					itemLevel3[pk.IdRekinAtasan] = append(
						itemLevel3[pk.IdRekinAtasan],
						rekinSubkegiatan[rekin.Id],
					)
				}
			}
		}

		// append PK ke pegawai
		pkByLevel[level][nip].Pks = append(
			pkByLevel[level][nip].Pks,
			pkAsn,
		)

		// Append item subkegiatan
		if item, ok := rekinSubkegiatan[rekin.Id]; ok && level == 6 {
			kodeSub := item.KodeSubkegiatan
			if _, ok := seenSub[kodeSub]; ok {
				continue
			}
			seenSub[kodeSub] = struct{}{}
			itemPk := pkopd.ItemPk{
				RekinId:  rekin.Id,
				KodeItem: kodeSub,
				NamaItem: item.NamaSubkegiatan,
				PaguItem: item.PaguSubkegiatan,
			}
			pkByLevel[level][nip].Item = append(
				pkByLevel[level][nip].Item,
				itemPk,
			)
			pkByLevel[level][nip].TotalPagu += itemPk.PaguItem
		}
		// total pagu untuk level 6
		pkByLevel[level][nip].TotalPagu = sumTotalPagu(pkByLevel[level][nip].Item)
	}

	// untuk level 4 Strategic (All Program)
	uniqueProgram := make(map[string]pkopd.ItemPk)

	for _, rekin := range rekins {
		if rekin.LevelPohon == 6 {
			if item, ok := rekinSubkegiatan[rekin.Id]; ok {

				if item.KodeProgram == "" {
					continue
				}
				kode := item.KodeProgram

				paguItem := sumPaguByProgram(rekinSubkegiatan, item.KodeProgram)

				uniqueProgram[kode] = pkopd.ItemPk{
					RekinId:  rekin.Id,
					KodeItem: kode,
					NamaItem: item.NamaProgram,
					PaguItem: paguItem,
				}
			}
		}
	}

	// untuk level 5 Tactical
	for idRekinAtasan, children := range itemLevel3 {

		// cari rekin atasannya
		rekinAtasan, ok := rekinById[idRekinAtasan]
		if !ok {
			continue
		}

		levelAtasan := rekinAtasan.LevelPohon
		nipAtasan := rekinAtasan.PegawaiId

		// defensive
		pegNode, ok := pkByLevel[levelAtasan][nipAtasan]
		if !ok {
			continue
		}

		// deduplicate program
		unique := make(map[string]pkopd.ItemPk)

		for _, child := range children {

			if child.KodeProgram == "" {
				continue
			}

			paguItem := sumPaguByProgram(rekinSubkegiatan, child.KodeProgram)
			unique[child.KodeProgram] = pkopd.ItemPk{
				RekinId:  idRekinAtasan,
				KodeItem: child.KodeProgram,
				NamaItem: child.NamaProgram,
				PaguItem: paguItem,
			}
		}

		// append hasil unik ke atasan
		existing := make(map[string]struct{})
		for _, it := range pegNode.Item {
			existing[it.KodeItem] = struct{}{}
		}

		for _, item := range unique {
			if _, ok := existing[item.KodeItem]; ok {
				continue
			}
			pegNode.Item = append(pegNode.Item, item)
		}
		// Total Pagu dari Item
		pegNode.TotalPagu = sumTotalPagu(pegNode.Item)
	}

	for _, peg := range pkByLevel[4] {
		// existing item pegawai
		existing := make(map[string]struct{})
		for _, it := range peg.Item {
			existing[it.KodeItem] = struct{}{}
		}
		for _, item := range uniqueProgram {
			// skip jika sudah ada
			if _, ok := existing[item.KodeItem]; ok {
				continue
			}
			peg.Item = append(peg.Item, item)
			// tandai sudah ada
			existing[item.KodeItem] = struct{}{}
		}
		// Total Pagu dari Item
		peg.TotalPagu = sumTotalPagu(peg.Item)
	}

	// sort rekin
	for _, pegawaiMap := range pkByLevel {
		for _, peg := range pegawaiMap {
			sort.Slice(peg.Pks, func(i, j int) bool {
				return peg.Pks[i].IdRekinPemilikPk <
					peg.Pks[j].IdRekinPemilikPk
			})

			sort.Slice(peg.Item, func(i, j int) bool {
				return peg.Item[i].KodeItem <
					peg.Item[j].KodeItem
			})
		}
	}

	pkItems := make([]pkopd.PkOpdByLevel, 0, len(pkByLevel))

	// 1. ambil semua level
	levels := make([]int, 0, len(pkByLevel))
	for level := range pkByLevel {
		// skip empty level
		// artinya pokin dari rekin tersebut tidak ditemukan
		if level == 0 {
			continue
		}
		levels = append(levels, level)
	}

	// 2. sort ascending
	sort.Ints(levels)

	// 3. build response sesuai urutan level
	for _, level := range levels {
		pegawaiMap := pkByLevel[level]

		pegawais := make([]pkopd.PkPegawai, 0, len(pegawaiMap))
		for _, peg := range pegawaiMap {
			pegawais = append(pegawais, *peg)
		}

		sort.Slice(pegawais, func(i, j int) bool {
			return pegawais[i].Nip < pegawais[j].Nip
		})

		pkItems = append(pkItems, pkopd.PkOpdByLevel{
			LevelPk:  level,
			Pegawais: pegawais,
		})
	}

	result := pkopd.PkOpdResponse{
		KodeOpd:       kodeOpd,
		NamaOpd:       namaOpd,
		KepalaOpd:     kepalaOpd,
		NipKepalaOpd:  nipKepalaOpd,
		Tahun:         tahun,
		PkItem:        pkItems,
		SasaranPemdas: sasaranPemdaResponses,
	}

	return result, nil
}

func (service *PkServiceImpl) HubungkanRekin(
	ctx context.Context,
	request pkopd.PkOpdRequest,
) (resp pkopd.PkOpdResponse, err error) {

	// 1. validasi
	if err = service.Validate.Struct(request); err != nil {
		log.Printf("Invalid hubungkan rekin request: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("validasi gagal")
	}

	tx, err := service.DB.Begin()
	if err != nil {
		log.Printf("Gagal memulai transaksi: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("gagal memulai transaksi")
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		}
	}()

	kodeOpd := request.KodeOpd
	tahun := request.Tahun
	tahunStr := strconv.Itoa(tahun)

	// 2. ambil OPD
	var opd opdmaster.OpdResponse
	opd, err = service.opdService.FindByKodeOpd(ctx, kodeOpd)
	if err != nil {
		log.Printf("[ERROR] Find OPD: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("OPD tidak ditemukan")
	}

	// 3. ambil rekin atasan
	var rekinAtasan rencanakinerja.RencanaKinerjaResponse
	// level 4 temukan sasaran pemda
	if request.LevelPk == 4 {
		sasaranPemdaId, err := strconv.Atoi(request.IdRekinAtasan)
		if err != nil {
			log.Printf("[ERROR] Find Rekin Pemda: %v", err)
			return pkopd.PkOpdResponse{}, fmt.Errorf("rekin pemda tidak ditemukan")
		}
		rekinPemda, err := service.pkRepository.FindSasaranPemdaById(ctx, tx, sasaranPemdaId)
		if err != nil {
			log.Printf("[ERROR] Find Rekin Pemda: %v", err)
			return pkopd.PkOpdResponse{}, fmt.Errorf("rekin pemda tidak ditemukan")
		}
		rekinAtasan = rencanakinerja.RencanaKinerjaResponse{
			Id:                 strconv.Itoa(rekinPemda.SasaranPemdaId),
			NamaRencanaKinerja: rekinPemda.SasaranPemda,
			PegawaiId:          rekinPemda.NipKepalaPemda,
			NamaPegawai:        rekinPemda.NamaKepalaPemda,
		}

	} else {
		rekinAtasan, err = service.rekinService.FindById(
			ctx,
			request.IdRekinAtasan,
			kodeOpd,
			tahunStr,
		)
		if err != nil {
			log.Printf("[ERROR] Find Rekin Atasan: %v", err)
			return pkopd.PkOpdResponse{}, fmt.Errorf("rekin atasan tidak ditemukan")
		}
	}

	// 4. ambil rekin pemilik PK
	var rekinPemilik rencanakinerja.RencanaKinerjaResponse
	rekinPemilik, err = service.rekinService.FindById(
		ctx,
		request.IdRekinPemilikPk,
		kodeOpd,
		tahunStr,
	)
	if err != nil {
		log.Printf("[ERROR] Find Rekin Pemilik: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("rekin pemilik tidak ditemukan")
	}

	var pk domain.PkOpd

	if request.LevelPk == 4 {
		pk = domain.PkOpd{
			KodeOpd: kodeOpd,
			NamaOpd: opd.NamaOpd,
			LevelPk: request.LevelPk,
			Tahun:   tahun,

			NipAtasan:     rekinAtasan.PegawaiId,
			NamaAtasan:    rekinAtasan.NamaPegawai,
			IdRekinAtasan: rekinAtasan.Id,
			RekinAtasan:   rekinAtasan.NamaRencanaKinerja,

			NipPemilikPk:     rekinPemilik.PegawaiId,
			NamaPemilikPk:    rekinPemilik.NamaPegawai,
			IdRekinPemilikPk: rekinPemilik.Id,
			RekinPemilikPk:   rekinPemilik.NamaRencanaKinerja,
			Keterangan:       "[REKIN-KEPALA-OPD]",
		}
	} else {
		pk = domain.PkOpd{
			KodeOpd: kodeOpd,
			NamaOpd: opd.NamaOpd,
			LevelPk: request.LevelPk,
			Tahun:   tahun,

			NipAtasan:     rekinAtasan.PegawaiId,
			NamaAtasan:    rekinAtasan.NamaPegawai,
			IdRekinAtasan: rekinAtasan.Id,
			RekinAtasan:   rekinAtasan.NamaRencanaKinerja,

			NipPemilikPk:     rekinPemilik.PegawaiId,
			NamaPemilikPk:    rekinPemilik.NamaPegawai,
			IdRekinPemilikPk: rekinPemilik.Id,
			RekinPemilikPk:   rekinPemilik.NamaRencanaKinerja,
		}
	}
	// 5. bentuk domain PK OPD

	// 6. simpan relasi
	if err = service.pkRepository.HubungkanRekin(ctx, tx, pk); err != nil {
		log.Printf("[ERROR] HubungkanRekin repo: %v", err)
		return pkopd.PkOpdResponse{}, fmt.Errorf("gagal menghubungkan rekin")
	}

	// 7. commit dulu sebelum read service
	if err = tx.Commit(); err != nil {
		return
	}

	// 8. ambil full response (transaction baru)
	return service.FindByKodeOpdTahun(ctx, kodeOpd, tahun)
}

func (service *PkServiceImpl) HubungkanAtasan(
	ctx context.Context,
	request pkopd.HubungkanAtasanRequest,
) (resp pkopd.PkOpdResponse, err error) {

	if err = service.Validate.Struct(request); err != nil {
		return pkopd.PkOpdResponse{}, fmt.Errorf("validasi gagal")
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return pkopd.PkOpdResponse{}, fmt.Errorf("gagal memulai transaksi")
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		}
	}()

	strukturOrganisasi := domain.StrukturOrganisasi{
		KodeOpd:    request.KodeOpd,
		Tahun:      request.Tahun,
		NipAtasan:  request.NipAtasan,
		NipBawahan: request.NipBawahan,
	}

	if err = service.strukturOrganisasiRepository.Create(ctx, tx, strukturOrganisasi); err != nil {
		return pkopd.PkOpdResponse{}, fmt.Errorf("gagal menghubungkan rekin")
	}

	if err = tx.Commit(); err != nil {
		return
	}

	return service.FindByKodeOpdTahun(ctx, request.KodeOpd, request.Tahun)
}

func (service *PkServiceImpl) KunciPK(
	ctx context.Context,
	request pkopd.KunciPkRequest,
) (pkopd.KunciPKResponse, error) {
	kunciPK := domain.KunciPK{
		IdPegawai:   request.IdPegawai,
		KodeOpd:     request.KodeOpd,
		Tahun:       request.Tahun,
		DikunciOleh: helper.GetUserInfo(ctx).Nip,
		DikunciPada: time.Now(),
		StatusPk:    "TERKUNCI",
		PkTerkunci:  true,
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return pkopd.KunciPKResponse{}, fmt.Errorf("gagal memulai transaksi")
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		}
	}()

	idKunci, err := service.pkRepository.KunciPK(ctx, tx, kunciPK)
	if err != nil {
		log.Printf("pkRepository.KunciPK error: %v", err)
		return pkopd.KunciPKResponse{}, err
	}

	// update pk_opd
	if err := service.syncRekinPemilikPk(
		ctx,
		tx,
		kunciPK,
	); err != nil {
		log.Printf("pkRepository.KunciPK error sync rekin: %v", err)
		return pkopd.KunciPKResponse{}, err
	}

	if err = tx.Commit(); err != nil {
		log.Printf("commit failed: %v", err)
		return pkopd.KunciPKResponse{}, err
	}
	// TODO -> Sync to penetapan service
	if err := service.penetapanClient.SyncPenetapanPkPegawai(context.Background(), kunciPK.IdPegawai, kunciPK.KodeOpd, kunciPK.Tahun); err != nil {
		log.Printf("sync penetapan gagal: %v", err)

		// Compensation: batalkan hasil KunciPK
		if _, bukaErr := service.BukaKunciPK(ctx, pkopd.KunciPkRequest{
			IdPegawai: kunciPK.IdPegawai,
			KodeOpd:   kunciPK.KodeOpd,
			Tahun:     kunciPK.Tahun,
		}); bukaErr != nil {
			log.Printf("gagal membatalkan KunciPK: %v", bukaErr)
		}

		return pkopd.KunciPKResponse{}, fmt.Errorf("sync ke penetapan gagal: %w", err)
	}
	log.Print("sync penetapan berhasil")

	return pkopd.KunciPKResponse{
		IdKunci:    idKunci,
		IdPegawai:  request.IdPegawai,
		StatusPk:   "TERKUNCI",
		PkTerkunci: true,
	}, nil
}

func (service *PkServiceImpl) BukaKunciPK(
	ctx context.Context,
	request pkopd.KunciPkRequest,
) (pkopd.KunciPKResponse, error) {
	// TODO: handle buka kunci untuk revisi dkk
	kunciPK := domain.KunciPK{
		IdPegawai:   request.IdPegawai,
		KodeOpd:     request.KodeOpd,
		Tahun:       request.Tahun,
		DikunciOleh: helper.GetUserInfo(ctx).Nip,
		DikunciPada: time.Now(),
		StatusPk:    "TERBUKA",
		PkTerkunci:  false,
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return pkopd.KunciPKResponse{}, fmt.Errorf("gagal memulai transaksi")
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		}
	}()

	idKunci, err := service.pkRepository.KunciPK(ctx, tx, kunciPK)
	if err != nil {
		log.Printf("pkRepository.KunciPK error: %v", err)
		return pkopd.KunciPKResponse{}, err
	}

	// update pk_opd
	if err := service.syncRekinPemilikPk(
		ctx,
		tx,
		kunciPK,
	); err != nil {
		log.Printf("pkRepository.KunciPK error sync rekin: %v", err)
		return pkopd.KunciPKResponse{}, err
	}

	if err = tx.Commit(); err != nil {
		log.Printf("commit failed: %v", err)
		return pkopd.KunciPKResponse{}, err
	}

	if err := service.penetapanClient.UpdateStatusPenetapanPkPegawai(context.Background(), kunciPK.IdPegawai, kunciPK.KodeOpd, kunciPK.Tahun); err != nil {
		log.Printf("update status penetapan gagal: %v", err)

		return pkopd.KunciPKResponse{}, fmt.Errorf("sync ke penetapan gagal: %w", err)
	}
	log.Print("sync penetapan berhasil")

	return pkopd.KunciPKResponse{
		IdKunci:    idKunci,
		IdPegawai:  request.IdPegawai,
		StatusPk:   "TERBUKA",
		PkTerkunci: false,
	}, nil
}

func translateJenisItem(level int) string {
	switch level {
	case 4:
		return "Strategic"
	case 5:
		return "Tactical"
	case 6:
		return "Operational"
	case 7:
		return "Operational N"
	default:
		return "-"
	}
}

func toSasaranPemdaResponse(
	list []domain.AllSasaranPemdaPk,
) []pkopd.SasaranPemdaPk {

	result := make([]pkopd.SasaranPemdaPk, 0, len(list))

	for _, sp := range list {
		result = append(result, pkopd.SasaranPemdaPk{
			NamaKepalaPemda:  sp.NamaKepalaPemda,
			NipKepalaPemda:   sp.NipKepalaPemda,
			IdSasaranPemda:   sp.SasaranPemdaId,
			NamaSasaranPemda: sp.SasaranPemda,
		})
	}

	return result
}

// Menghitung pagu anggran by kode program
// dibutuhkan untuk level 4 dan 5
func sumPaguByProgram(data map[string]domain.AllItemPk, kodeProgram string) int64 {
	var total int64

	seen := make(map[string]bool)

	for _, item := range data {
		if item.KodeProgram == kodeProgram {
			// skip kalau sudah pernah dihitung
			if seen[item.KodeSubkegiatan] {
				continue
			}

			seen[item.KodeSubkegiatan] = true
			total += item.PaguSubkegiatan
		}
	}

	return total
}

func SortKodeProgram(items []pkopd.ItemPk) {
	sort.Slice(items, func(i, j int) bool {
		return compareKodeProgram(items[i].KodeItem, items[j].KodeItem)
	})
}

func compareKodeProgram(a, b string) bool {
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")

	max := len(aParts)
	if len(bParts) > max {
		max = len(bParts)
	}

	for i := 0; i < max; i++ {

		if i >= len(aParts) {
			return true
		}
		if i >= len(bParts) {
			return false
		}

		aNum, aErr := strconv.Atoi(aParts[i])
		bNum, bErr := strconv.Atoi(bParts[i])

		// jika dua-duanya angka → compare numerik
		if aErr == nil && bErr == nil {
			if aNum != bNum {
				return aNum < bNum
			}
			continue
		}

		// fallback string compare
		if aParts[i] != bParts[i] {
			return aParts[i] < bParts[i]
		}
	}

	return a < b
}

// jumlah TotalPagu
func sumTotalPagu(items []pkopd.ItemPk) int64 {
	var total int64
	for _, item := range items {
		total += item.PaguItem
	}
	return total
}

func replaceKode(kode, kodeOpd string) string {
	kParts := strings.Split(kode, ".")
	opdParts := strings.Split(kodeOpd, ".")

	if len(kParts) < 2 || len(opdParts) < 2 {
		return kode
	}
	// hanya replace jika prefix = X.XX
	if kParts[0] == "X" || kParts[1] == "XX" {
		return kode
	}

	// validasi kodeOpd (harus angka, opsional tapi bagus)
	if opdParts[0] == "" || opdParts[1] == "" {
		return kode
	}

	// ambil 2 segment pertama
	newPrefix := opdParts[0] + "." + opdParts[1]

	// gabungkan dengan sisa kode lama
	return newPrefix + "." + strings.Join(kParts[2:], ".")
}

// buildAtasanMap digunakan untuk membuat map (key value) atasan by idPegawai bawahan
// buildAtasanMap memberikan daftar possible atasan by jalur pokin
// ini berbeda dengan atasan di struktur organisasi, disana sudah jelas siapa saja atasannya
func buildAtasanMap(rekins []rencanakinerja.RencanaKinerjaResponse) map[string][]pkopd.AtasanCandidate {
	if len(rekins) <= 0 {
		return map[string][]pkopd.AtasanCandidate{}
	}
	candidates := make(map[string][]pkopd.AtasanCandidate)
	index := make(map[int][]rencanakinerja.RencanaKinerjaResponse)
	seenAtasan := make(map[string]map[string]bool)
	for _, r := range rekins {
		index[r.IdPohon] = append(index[r.IdPohon], r)
	}

	for _, rekin := range rekins {
		parentId := rekin.IdParentPohon
		if parentId == 0 {
			continue
		}

		allParents := collectParents(index, parentId)
		pegawaiId := rekin.PegawaiId
		// level -> parent
		// levelPegawai 4 -> kosong, ambil dari pokin pemda
		// levelPegawai 5 -> pegawai level 4
		// levelPegawai 6 -> pegawai level 4 dan 5
		// levelPegawai 7,8,... -> pegawai level 6

		if _, ok := seenAtasan[pegawaiId]; !ok {
			seenAtasan[pegawaiId] = make(map[string]bool)
		}

		for _, parent := range allParents {
			if !isValidAtasan(rekin.LevelPohon, parent.LevelPohon) {
				continue
			}
			parentPegawaiId := parent.PegawaiId

			if seenAtasan[pegawaiId][parentPegawaiId] {
				continue
			}
			seenAtasan[pegawaiId][parentPegawaiId] = true

			candidates[pegawaiId] = append(candidates[pegawaiId], pkopd.AtasanCandidate{
				IdPegawai:           parent.PegawaiId,
				NamaPegawai:         parent.NamaPegawai,
				LevelPegawai:        parent.LevelPohon,
				KodeOpd:             parent.KodeOpd.KodeOpd,
				NamaOpd:             parent.KodeOpd.NamaOpd,
				IdPohonAtasan:       parent.IdPohon,
				IdParentPohonAtasan: parent.IdParentPohon,
			})
		}

	}
	// sort
	for pegawaiId := range candidates {
		sort.Slice(candidates[pegawaiId], func(i, j int) bool {
			return candidates[pegawaiId][i].LevelPegawai < candidates[pegawaiId][j].LevelPegawai
		})
	}

	return candidates
}

// collectParents digunakan untuk collect parentPokin secara recursive
// hingga ke ujung id parent
func collectParents(
	index map[int][]rencanakinerja.RencanaKinerjaResponse,
	startParentId int,
) []rencanakinerja.RencanaKinerjaResponse {

	var result []rencanakinerja.RencanaKinerjaResponse
	visited := make(map[int]bool)

	queue := []int{startParentId}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if visited[current] {
			continue
		}
		visited[current] = true

		parents := index[current]
		result = append(result, parents...)

		for _, p := range parents {
			if p.IdParentPohon != 0 {
				queue = append(queue, p.IdParentPohon)
			}
		}
	}

	return result
}

// isValidAtasan adalah daftar atasan per level
// fungsi ini untuk memudahkan kontrol allowed atasan
// karena ada case level 6 bisa ke level 4 dan 5
// dan level 7 keatas hanya bisa ke level 6
func isValidAtasan(childLevel int, parentLevel int) bool {
	switch childLevel {
	case 4:
		return false
	case 5:
		return parentLevel == 4
	case 6:
		return parentLevel == 4 || parentLevel == 5
	default: // 7,8,...
		return parentLevel == 6
	}
}

// buildLevel4Candidates adalah fungsi untuk membuat kandidat atasan pegawai level 4
// pada opd setda, terdapat 2 jabatan pegawai yang ber level 4
// sekda dan asisten:
// sekda mengarah ke kepala daerah
// aisten mengarah ke sekda
func buildLevel4Candidates(sasaranPemdas []domain.AllSasaranPemdaPk) []pkopd.AtasanCandidate {
	if len(sasaranPemdas) <= 0 {
		return []pkopd.AtasanCandidate{}
	}
	seen := make(map[string]bool)
	var result []pkopd.AtasanCandidate

	for _, sp := range sasaranPemdas {
		nip := sp.NipKepalaPemda
		if seen[nip] {
			continue
		}

		seen[nip] = true

		result = append(result, pkopd.AtasanCandidate{
			IdPegawai:    nip,
			NamaPegawai:  sp.NamaKepalaPemda,
			LevelPegawai: 3,
		})
	}
	return result
}

func resolveLevel4Candidates(
	rekin rencanakinerja.RencanaKinerjaResponse,
	rekins []rencanakinerja.RencanaKinerjaResponse,
	sasaranPemdas []domain.AllSasaranPemdaPk,
	jabatanPegawai string,
	pegawaiByNip map[string]pegawai.PegawaiResponse,
) []pkopd.AtasanCandidate {

	jabatanPegawai = normalizeNama(jabatanPegawai)
	namaOpd := normalizeNama(rekin.KodeOpd.NamaOpd)

	// hanya berlaku untuk Setda
	if namaOpd != "SEKRETARIATDAERAH" {
		return buildLevel4Candidates(sasaranPemdas)
	}

	if jabatanPegawai == "SEKRETARISDAERAH" {
		return buildLevel4Candidates(sasaranPemdas)
	}

	if strings.Contains(jabatanPegawai, "ASISTEN") {
		seen := make(map[string]bool)
		var result []pkopd.AtasanCandidate

		for _, r := range rekins {
			if r.LevelPohon != 4 {
				continue
			}

			if normalizeNama(r.KodeOpd.NamaOpd) != "SEKRETARIATDAERAH" {
				continue
			}

			pegawaiAtasan, ok := pegawaiByNip[r.PegawaiId]
			if !ok {
				continue
			}

			if normalizeNama(pegawaiAtasan.NamaJabatan) != "SEKRETARISDAERAH" {
				continue
			}

			if seen[r.PegawaiId] {
				continue
			}
			seen[r.PegawaiId] = true

			result = append(result, pkopd.AtasanCandidate{
				IdPegawai:    r.PegawaiId,
				NamaPegawai:  r.NamaPegawai,
				LevelPegawai: 4,
				KodeOpd:      r.KodeOpd.KodeOpd,
				NamaOpd:      r.KodeOpd.NamaOpd,
			})
		}

		return result
	}

	return nil
}

// normaizeNama akan membuang spasi dan membuat karakter
// jadi kapital semua
func normalizeNama(namaJabatan string) string {
	fixedNama := strings.ReplaceAll(namaJabatan, " ", "")
	return strings.ToUpper(fixedNama)
}

func (service *PkServiceImpl) FindPkPenetapan(
	ctx context.Context,
	idPegawai string,
	kodeOpd string,
	tahun int,
) ([]pkopd.PkAsn, error) {
	log.Printf("[INFO] FIND PK PENETAPAN BY IDPEGAWAI KODE OPD TAHUN")
	tx, err := service.DB.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx)
	pks, err := service.pkRepository.FindPkPegawaiPenetapan(ctx, tx, idPegawai, kodeOpd, tahun)
	if err != nil {
		log.Printf("Error find pk pegawai penetapan: %v", err)
		return nil, err
	}
	// validate data pks
	levels := make(map[int]struct{})
	for _, pk := range pks {
		levels[pk.LevelPk] = struct{}{}
	}

	if len(levels) == 0 {
		return nil, &helper.BusinessError{
			Message: "pegawai tidak memiliki PK terkunci",
		}
	}

	// idk why ada ini
	// if len(levels) != 1 {
	// 	return nil, &helper.BusinessError{
	// 		Message: "pegawai memiliki PK pada lebih dari satu level",
	// 	}
	// }
	// end validate
	idRekins := make([]string, 0, len(pks))
	idSasaranOpds := make([]int, 0)
	for _, pk := range pks {
		idRekins = append(idRekins, pk.IdRekinPemilikPk)
		idSasaranOpds = append(idSasaranOpds, int(pk.SasaranOpdId))
	}
	indikatorRekins, err := service.pkRepository.IndikatorTargetPkByIdRekins(ctx, tx, idRekins)
	if err != nil {
		log.Printf("Error find indikator pk penetapan: %v", err)
		return nil, err
	}
	renaksiRekins, err := service.pkRepository.RenaksiPkByIdRekins(ctx, tx, idRekins)
	if err != nil {
		log.Printf("Error find renaksi pk penetapan: %v", err)
		return nil, err
	}
	// KHUSUS LEVEL 1
	indikatorSasaranOpd, err := service.pkRepository.IndikatorTargetSasaranOpd(ctx, tx, tahun, idSasaranOpds)
	if err != nil {
		log.Printf("Error find indikator sasaran opd: %v", err)
		return nil, err
	}

	result := make([]pkopd.PkAsn, 0, len(pks))
	for _, pk := range pks {
		var anggaranPk int
		indikatorSelected := indikatorRekins[pk.IdRekinPemilikPk]
		indikatorPks := make([]pkopd.IndikatorPk, 0, len(indikatorSelected))
		for _, ind := range indikatorSelected {
			targets := make([]pkopd.TargetIndPk, 0, len(ind.Target))
			for _, tar := range ind.Target {
				targets = append(targets,
					pkopd.TargetIndPk{
						IdIndikator: tar.IndikatorId,
						IdTarget:    tar.Id,
						Target:      tar.Target,
						Satuan:      tar.Satuan,
					})
			}
			indikatorPks = append(indikatorPks,
				pkopd.IndikatorPk{
					IdRekin:     ind.RencanaKinerjaId,
					IdIndikator: ind.Id,
					Indikator:   ind.Indikator,
					Targets:     targets,
				})
		}
		for _, indss := range indikatorSasaranOpd[int(pk.SasaranOpdId)] {
			targets := make([]pkopd.TargetIndPk, 0)
			for _, tar := range indss.Target {
				targets = append(targets,
					pkopd.TargetIndPk{
						IdIndikator: tar.IndikatorId,
						IdTarget:    tar.Id,
						Target:      tar.Target,
						Satuan:      tar.Satuan,
					})
			}
			indikatorPks = append(indikatorPks,
				pkopd.IndikatorPk{
					IdRekin:     pk.IdRekinPemilikPk,
					IdIndikator: indss.Id,
					Indikator:   indss.Indikator,
					Targets:     targets,
					Keterangan:  "INDIKATOR SASARAN OPD",
				})
		}
		// renaksi pk
		renaksiSelected := renaksiRekins[pk.IdRekinPemilikPk]
		pelaksanaans := make([]pkopd.RenaksiItem, 0, len(renaksiSelected))
		for _, ren := range renaksiSelected {
			bobots := make([]pkopd.BobotBulanan, 0, len(ren.Pelaksanaan))
			for _, bl := range ren.Pelaksanaan {
				bobots = append(bobots,
					pkopd.BobotBulanan{
						Id:    bl.Id,
						Bulan: bl.Bulan,
						Bobot: bl.Bobot,
					})
			}
			pelaksanaans = append(pelaksanaans,
				pkopd.RenaksiItem{
					Id:               ren.Id,
					RencanaKinerjaId: ren.RencanaKinerjaId,
					NamaRencanaAksi:  ren.NamaRencanaAksi,
					Urutan:           ren.Urutan,
					Anggaran:         ren.Anggaran,
					KodeOpd:          ren.KodeOpd,
					Pelaksanaan:      bobots,
				})
			anggaranPk = anggaranPk + ren.Anggaran
		}

		result = append(result, pkopd.PkAsn{
			Id:               pk.Id,
			KodeOpd:          pk.KodeOpd,
			NamaOpd:          pk.NamaOpd,
			LevelPk:          pk.LevelPk,
			NipAtasan:        pk.NipAtasan,
			NamaAtasan:       pk.NamaAtasan,
			IdRekinAtasan:    pk.IdRekinAtasan,
			RekinAtasan:      pk.RekinAtasan,
			NipPemilikPk:     pk.NipPemilikPk,
			NamaPemilikPk:    pk.NamaPemilikPk,
			SasaranOpdId:     pk.SasaranOpdId,
			IdRekinPemilikPk: pk.IdRekinPemilikPk,
			RekinPemilikPk:   pk.RekinPemilikPk,
			AnggaranPk:       anggaranPk,
			Tahun:            pk.Tahun,
			Keterangan:       pk.Keterangan,
			Indikators:       indikatorPks,
			Renaksis:         pelaksanaans,
		})
	}
	return result, nil
}

func (service *PkServiceImpl) syncRekinPemilikPk(
	ctx context.Context,
	tx *sql.Tx,
	kunciPK domain.KunciPK,
) error {
	if kunciPK.StatusPk == "TERBUKA" {

	}
	pkPegawais, err := service.pkRepository.FindPkPegawaiPenetapan(
		ctx,
		tx,
		kunciPK.IdPegawai,
		kunciPK.KodeOpd,
		kunciPK.Tahun,
	)
	if err != nil {
		return fmt.Errorf("find pk pegawai: %w", err)
	}

	if len(pkPegawais) == 0 {
		return nil
	}

	idRekinSet := make(map[string]struct{})

	for _, pkPeg := range pkPegawais {
		if pkPeg.IdRekinPemilikPk != "" {
			idRekinSet[pkPeg.IdRekinPemilikPk] = struct{}{}
		}

		if pkPeg.IdRekinAtasan != "" {
			idRekinSet[pkPeg.IdRekinAtasan] = struct{}{}
		}
	}

	if len(idRekinSet) == 0 {
		return nil
	}

	idRekins := make([]string, 0, len(idRekinSet))
	for idRekin := range idRekinSet {
		idRekins = append(idRekins, idRekin)
	}

	rekinPegawais, err := service.rekinService.FindByIdRekins(
		ctx,
		idRekins,
	)
	if err != nil {
		return fmt.Errorf("find rekin pegawai: %w", err)
	}

	rekinMap := make(map[string]rencanakinerja.RencanaKinerjaResponse, len(rekinPegawais))

	for _, rekin := range rekinPegawais {
		rekinMap[rekin.Id] = rekin
	}

	newPkPegawais := make([]domain.PkOpd, len(pkPegawais))

	for i, pkPeg := range pkPegawais {
		newPkPegawais[i] = pkPeg

		if rekin, ok := rekinMap[pkPeg.IdRekinPemilikPk]; ok {
			newPkPegawais[i].RekinPemilikPk =
				rekin.NamaRencanaKinerja
		}

		if rekin, ok := rekinMap[pkPeg.IdRekinAtasan]; ok {
			newPkPegawais[i].RekinAtasan =
				rekin.NamaRencanaKinerja
		}
	}

	if err := service.pkRepository.UpdatePkPegawais(
		ctx,
		tx,
		newPkPegawais,
	); err != nil {
		return fmt.Errorf("update pk pegawais: %w", err)
	}

	return nil
}

func (service *PkServiceImpl) FindPkPenetapanRenja(
	ctx context.Context,
	idPegawai string,
	kodeOpd string,
	tahun int,
) ([]pkopd.RenjaItem, error) {
	log.Printf("[INFO] FIND PK PENETAPAN RENJA BY IDPEGAWAI KODE OPD TAHUN")
	tx, err := service.DB.Begin()
	if err != nil {
		log.Printf("Error starting transaction: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx)
	pks, err := service.pkRepository.FindPkPegawaiPenetapan(ctx, tx, idPegawai, kodeOpd, tahun)
	if err != nil {
		log.Printf("Error find pk pegawai penetapan: %v", err)
		return nil, err
	}
	// validate data pks
	levels := make(map[int]struct{})
	for _, pk := range pks {
		levels[pk.LevelPk] = struct{}{}
	}

	if len(levels) == 0 {
		return nil, &helper.BusinessError{
			Message: "pegawai tidak memiliki PK terkunci",
		}
	}

	// idk why ada ini
	// if len(levels) != 1 {
	// 	return nil, &helper.BusinessError{
	// 		Message: "pegawai memiliki PK pada lebih dari satu level",
	// 	}
	// }

	var levelPk int
	for level := range levels {
		levelPk = level
	}
	// end validate
	idRekins := make([]string, 0, len(pks))
	for _, pk := range pks {
		idRekins = append(idRekins, pk.IdRekinPemilikPk)
	}
	// cari rekin bawahan jika level pokin == 5 atau role level 2
	pkBawahans, err := service.pkRepository.FindBawahansByKodeOpdTahunIdRekinAtasans(ctx, tx, kodeOpd, tahun, idRekins)
	if err != nil {
		log.Printf("Error find pk bawahans: %v", err)
		return nil, err
	}
	rekinSet := make(map[string]struct{})
	rekinRenjas := make([]string, 0)

	switch levelPk {
	case 4, 5:
		for _, pk := range pks {
			for _, pkb := range pkBawahans[pk.IdRekinPemilikPk] {
				if _, ok := rekinSet[pkb.IdRekinPemilikPk]; ok {
					continue
				}
				rekinSet[pkb.IdRekinPemilikPk] = struct{}{}
				rekinRenjas = append(rekinRenjas, pkb.IdRekinPemilikPk)
			}
		}

	case 6:
		for _, pk := range pks {
			if _, ok := rekinSet[pk.IdRekinPemilikPk]; ok {
				continue
			}
			rekinSet[pk.IdRekinPemilikPk] = struct{}{}
			rekinRenjas = append(rekinRenjas, pk.IdRekinPemilikPk)
		}
	}
	renjas, err := service.pkRepository.FindSubkegiatanByKodeOpdTahunRekinIds(ctx, tx,
		kodeOpd, tahun, rekinRenjas)
	if err != nil {
		log.Printf("Error find renja pk penetapan: %v", err)
		return nil, err
	}
	kodeSubkegiatans := make([]string, 0)
	kodeKegiatans := make([]string, 0)
	kodePrograms := make([]string, 0)
	for _, renja := range renjas {
		// untuk pagu
		kodeSubkegiatans = append(
			kodeSubkegiatans,
			renja.KodeSubkegiatan)
		kodeKegiatans = append(
			kodeKegiatans,
			renja.KodeKegiatan)
		kodePrograms = append(
			kodePrograms,
			renja.KodeProgram)
	}
	indikatorPerKode, err := service.pkRepository.IndikatorRenjaByKodeOpdTahun(ctx, tx, kodeOpd, tahun)
	if err != nil {
		log.Printf("Error find indikator renja pk penetapan: %v", err)
		return nil, err
	}
	paguPerSubkegiatan, err := service.pkRepository.FindPaguPkByKodeSubkegiatans(ctx, tx, kodeOpd, tahun, kodeSubkegiatans)
	if err != nil {
		log.Printf("Error find pagu renja pk penetapan: %v", err)
		return nil, err
	}
	paguPerKegiatan, err := service.pkRepository.PaguKegiatanByKodeOpdTahunKodeKegiatans(ctx, tx, kodeOpd, tahun, kodeKegiatans)
	if err != nil {
		log.Printf("Error find pagu renja kegiatan penetapan: %v", err)
		return nil, err
	}
	paguPerProgram, err := service.pkRepository.PaguProgramByKodeOpdTahunKodePrograms(ctx, tx, kodeOpd, tahun, kodePrograms)
	if err != nil {
		log.Printf("Error find pagu renja program penetapan: %v", err)
		return nil, err
	}

	renjaItems := make([]pkopd.RenjaItem, 0)
	uniqueSubkegiatan := make(map[string]struct{})
	for _, pk := range pks {

		switch levelPk {
		case 4, 5:
			for _, pkb := range pkBawahans[pk.IdRekinPemilikPk] {
				itemRenja := renjas[pkb.IdRekinPemilikPk]
				if itemRenja.KodeSubkegiatan == "" {
					continue
				}

				if _, exists := uniqueSubkegiatan[itemRenja.KodeProgram]; exists {
					continue
				}

				uniqueSubkegiatan[itemRenja.KodeProgram] = struct{}{}

				renjaItems = append(renjaItems, pkopd.RenjaItem{
					NamaPemilikPk:    pk.NamaPemilikPk,
					NipPemilikPk:     pk.NipPemilikPk,
					IdRekinPemilikPk: pk.IdRekinPemilikPk,
					LevelPk:          pk.LevelPk,

					KodeProgram:       itemRenja.KodeProgram,
					NamaProgram:       itemRenja.NamaProgram,
					PaguProgram:       paguPerProgram[itemRenja.KodeProgram],
					IndikatorPrograms: toWebIndikatorRenjas(indikatorPerKode[itemRenja.KodeProgram]),

					KodeKegiatan:       itemRenja.KodeKegiatan,
					NamaKegiatan:       itemRenja.NamaKegiatan,
					PaguKegiatan:       paguPerKegiatan[itemRenja.KodeKegiatan],
					IndikatorKegiatans: toWebIndikatorRenjas(indikatorPerKode[itemRenja.KodeKegiatan]),

					KodeSubkegiatan:       itemRenja.KodeSubkegiatan,
					NamaSubkegiatan:       itemRenja.NamaSubkegiatan,
					PaguSubkegiatan:       paguPerSubkegiatan[itemRenja.KodeSubkegiatan],
					IndikatorSubkegiatans: toWebIndikatorRenjas(indikatorPerKode[itemRenja.KodeSubkegiatan]),
				})
			}

		case 6:
			itemRenja := renjas[pk.IdRekinPemilikPk]
			if itemRenja.KodeSubkegiatan == "" {
				continue
			}

			if _, exists := uniqueSubkegiatan[itemRenja.KodeSubkegiatan]; exists {
				continue
			}

			uniqueSubkegiatan[itemRenja.KodeSubkegiatan] = struct{}{}
			renjaItems = append(renjaItems, pkopd.RenjaItem{
				NamaPemilikPk:    pk.NamaPemilikPk,
				NipPemilikPk:     pk.NipPemilikPk,
				IdRekinPemilikPk: pk.IdRekinPemilikPk,
				LevelPk:          pk.LevelPk,

				KodeProgram:       itemRenja.KodeProgram,
				NamaProgram:       itemRenja.NamaProgram,
				PaguProgram:       paguPerProgram[itemRenja.KodeProgram],
				IndikatorPrograms: toWebIndikatorRenjas(indikatorPerKode[itemRenja.KodeProgram]),

				KodeKegiatan:       itemRenja.KodeKegiatan,
				NamaKegiatan:       itemRenja.NamaKegiatan,
				PaguKegiatan:       paguPerKegiatan[itemRenja.KodeKegiatan],
				IndikatorKegiatans: toWebIndikatorRenjas(indikatorPerKode[itemRenja.KodeKegiatan]),

				KodeSubkegiatan:       itemRenja.KodeSubkegiatan,
				NamaSubkegiatan:       itemRenja.NamaSubkegiatan,
				PaguSubkegiatan:       paguPerSubkegiatan[itemRenja.KodeSubkegiatan],
				IndikatorSubkegiatans: toWebIndikatorRenjas(indikatorPerKode[itemRenja.KodeSubkegiatan]),
			})
		}
	}

	return renjaItems, nil
}

func toWebIndikatorRenjas(
	indikators []domain.IndikatorRenja,
) []pkopd.IndikatorRenja {

	result := make([]pkopd.IndikatorRenja, 0, len(indikators))

	for _, ind := range indikators {
		targets := make([]pkopd.TargetRenja, 0, len(ind.Targets))

		for _, tar := range ind.Targets {
			targets = append(targets, pkopd.TargetRenja{
				Id:     tar.Id,
				Target: tar.Target,
				Satuan: tar.Satuan,
				Tahun:  tar.Tahun,
			})
		}

		result = append(result, pkopd.IndikatorRenja{
			Id:        ind.Id,
			Indikator: ind.Indikator,
			Targets:   targets,
		})
	}

	return result
}
