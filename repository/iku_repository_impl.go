package repository

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/domain"
	"fmt"
	"sort"
	"strconv"
)

type IkuRepositoryImpl struct {
}

func NewIkuRepositoryImpl() *IkuRepositoryImpl {
	return &IkuRepositoryImpl{}
}

// iku pemda
func (repository *IkuRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx, tahunAwal string, tahunAkhir string, jenisPeriode string) ([]domain.Indikator, error) {
	query := `
       WITH indikator_tujuan AS (
    SELECT
        i.kode_indikator as indikator_id,
        i.indikator,
        i.rumus_perhitungan,
        i.sumber_data,
        i.created_at as indikator_created_at,
        i.iku_active,
        t.id as target_id,
        t.target,
        t.satuan,
        t.tahun as target_tahun,
        'Tujuan Pemda' as sumber,
        tp.id as parent_id,
        tp.tujuan_pemda as parent_name,
        tp.tahun_awal_periode,
        tp.tahun_akhir_periode,
        tp.jenis_periode,
        CASE
            WHEN pk_tematik.id IS NULL THEN false
            ELSE COALESCE(pk_tematik.is_active, false)
        END as is_active,
        CASE
            WHEN pk_tematik.id IS NULL THEN false
            ELSE true
        END as is_exists,
        COALESCE(tpv.is_hide, 0) as is_hide
    FROM tb_indikator_matrix_pemda i
    INNER JOIN tb_tujuan_pemda tp ON i.tujuan_pemda_id = tp.id
    LEFT JOIN tb_target_pemda t
        ON t.kode_indikator = i.kode_indikator AND t.jenis = 'renstra'
    LEFT JOIN tb_pohon_kinerja pk_tematik ON tp.tematik_id = pk_tematik.id
    LEFT JOIN tb_tujuan_pemda_view tpv ON tp.id = tpv.id_tujuan_pemda
    WHERE tp.tahun_awal_periode = ?
    AND tp.tahun_akhir_periode = ?
    AND tp.jenis_periode = ?
    AND i.jenis = 'renstra'
),
indikator_sasaran AS (
    SELECT
        i.kode_indikator as indikator_id,
        i.indikator,
        i.rumus_perhitungan,
        i.sumber_data,
        i.created_at as indikator_created_at,
        i.iku_active,
        t.id as target_id,
        t.target,
        t.satuan,
        t.tahun as target_tahun,
        'Sasaran Pemda' as sumber,
        sp.id as parent_id,
        sp.sasaran_pemda as parent_name,
        sp.tahun_awal,
        sp.tahun_akhir,
        sp.jenis_periode,
        COALESCE(pk_subtematik.is_active, false) as is_active,
        CASE
            WHEN pk_subtematik.id IS NULL THEN false
            WHEN (pk_anc1.level_pohon = 0 OR pk_anc2.level_pohon = 0 OR pk_anc3.level_pohon = 0) THEN true
            ELSE false
        END as is_exists,
        COALESCE(tpv.is_hide, 0) as is_hide
    FROM tb_indikator_matrix_pemda i
    INNER JOIN tb_sasaran_pemda sp ON i.sasaran_pemda_id = sp.id
    LEFT JOIN tb_target_pemda t
        ON t.kode_indikator = i.kode_indikator AND t.jenis = 'renstra'
    LEFT JOIN tb_tujuan_pemda tp ON sp.tujuan_pemda_id = tp.id
    INNER JOIN tb_pohon_kinerja pk_subtematik ON sp.subtema_id = pk_subtematik.id
    LEFT JOIN tb_pohon_kinerja pk_anc1 ON pk_anc1.id = pk_subtematik.parent
    LEFT JOIN tb_pohon_kinerja pk_anc2 ON pk_anc2.id = pk_anc1.parent
    LEFT JOIN tb_pohon_kinerja pk_anc3 ON pk_anc3.id = pk_anc2.parent
    LEFT JOIN tb_tujuan_pemda_view tpv ON tp.id = tpv.id_tujuan_pemda
    WHERE sp.tahun_awal = ?
    AND sp.tahun_akhir = ?
    AND sp.jenis_periode = ?
    AND i.jenis = 'renstra'
)
SELECT * FROM (
    SELECT * FROM indikator_tujuan WHERE is_exists = true
    UNION ALL
    SELECT * FROM indikator_sasaran WHERE is_exists = true
) combined
WHERE indikator IS NOT NULL
ORDER BY indikator_created_at ASC`

	rows, err := tx.QueryContext(ctx, query,
		tahunAwal, tahunAkhir, jenisPeriode,
		tahunAwal, tahunAkhir, jenisPeriode,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indikatorMap := make(map[string]*domain.Indikator)

	for rows.Next() {
		var (
			indikatorId        sql.NullString
			indikator          sql.NullString
			rumusPerhitungan   sql.NullString
			sumberData         sql.NullString
			indikatorCreatedAt sql.NullTime
			ikuActive          bool
			targetId           sql.NullInt64
			target             sql.NullString
			satuan             sql.NullString
			targetTahun        sql.NullString
			sumber             string
			parentId           sql.NullInt64
			parentName         sql.NullString
			tahunAwal          string
			tahunAkhir         string
			jenisPeriodeData   string
			isActive           bool
			isExists           bool
			isHide             sql.NullBool
		)

		err := rows.Scan(
			&indikatorId,
			&indikator,
			&rumusPerhitungan,
			&sumberData,
			&indikatorCreatedAt,
			&ikuActive,
			&targetId,
			&target,
			&satuan,
			&targetTahun,
			&sumber,
			&parentId,
			&parentName,
			&tahunAwal,
			&tahunAkhir,
			&jenisPeriodeData,
			&isActive,
			&isExists,
			&isHide,
		)
		if err != nil {
			return nil, err
		}

		if !indikator.Valid || !indikatorId.Valid || !isExists {
			continue
		}

		item, exists := indikatorMap[indikatorId.String]
		if !exists {
			tahunAwalInt, _ := strconv.Atoi(tahunAwal)
			tahunAkhirInt, _ := strconv.Atoi(tahunAkhir)

			var targets []domain.Target
			for tahun := tahunAwalInt; tahun <= tahunAkhirInt; tahun++ {
				tahunStr := strconv.Itoa(tahun)
				targets = append(targets, domain.Target{
					Id:          "-",
					IndikatorId: indikatorId.String,
					Target:      "",
					Satuan:      "",
					Tahun:       tahunStr,
				})
			}

			item = &domain.Indikator{
				Id:               indikatorId.String,
				Indikator:        indikator.String,
				RumusPerhitungan: rumusPerhitungan,
				SumberData:       sumberData,
				CreatedAt:        indikatorCreatedAt.Time,
				Sumber:           sumber,
				ParentId:         int(parentId.Int64),
				ParentName:       parentName.String,
				Target:           targets,
				IsActive:         isActive,
				IkuActive:        ikuActive,
				IsHide:           isHide.Valid && isHide.Bool,
			}
			indikatorMap[indikatorId.String] = item
		}

		if targetId.Valid && targetTahun.Valid {
			tahunInt, _ := strconv.Atoi(targetTahun.String)
			tahunAwalInt, _ := strconv.Atoi(tahunAwal)
			if tahunInt >= tahunAwalInt {
				idx := tahunInt - tahunAwalInt
				if idx >= 0 && idx < len(item.Target) {
					item.Target[idx] = domain.Target{
						Id:          strconv.FormatInt(targetId.Int64, 10),
						IndikatorId: indikatorId.String,
						Target:      target.String,
						Satuan:      satuan.String,
						Tahun:       targetTahun.String,
					}
				}
			}
		}
	}

	result := make([]domain.Indikator, 0, len(indikatorMap))
	for _, item := range indikatorMap {
		result = append(result, *item)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].Indikator < result[j].Indikator
		}
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}

func (repository *IkuRepositoryImpl) FindAllIkuOpd(ctx context.Context, tx *sql.Tx, kodeOpd string, tahunAwal string, tahunAkhir string, jenisPeriode string) ([]domain.Indikator, error) {
	// Query untuk mengambil indikator dari tujuan OPD
	scriptTujuan := `
       SELECT 
	'Tujuan OPD' as jenis,
	t.id as parent_id,
	t.tujuan as nama_parent,
	i.kode_indikator as indikator_id,
	i.indikator,
	COALESCE(i.definisi_operasional, '') as definisi_operasional,
	COALESCE(i.rumus_perhitungan, '') as rumus_perhitungan,
	COALESCE(i.sumber_data, '') as sumber_data,
	i.iku_active,
	tg.id as target_id,
	tg.target,
	tg.satuan,
	tg.tahun,
	false as is_hide
	FROM tb_tujuan_opd t
	LEFT JOIN tb_indikator_matrix i ON t.id = i.tujuan_opd_id AND i.jenis = 'renstra'
	LEFT JOIN tb_target tg ON i.kode_indikator = tg.indikator_id
	WHERE t.kode_opd = ?
	AND t.tahun_awal = ?
	AND t.tahun_akhir = ?
	AND t.jenis_periode = ?
	AND (tg.tahun IS NULL OR (CAST(tg.tahun AS SIGNED) BETWEEN CAST(? AS SIGNED) AND CAST(? AS SIGNED)))
    `

	// Query untuk mengambil indikator dari sasaran OPD
	scriptSasaran := `
	SELECT 
	'Sasaran OPD' as jenis,
	so.id as parent_id,
	so.nama_sasaran_opd as nama_parent,
	i.kode_indikator as indikator_id,
	i.indikator,
	COALESCE(i.definisi_operasional, '') as definisi_operasional,
	COALESCE(i.rumus_perhitungan, '') as rumus_perhitungan,
	COALESCE(i.sumber_data, '') as sumber_data,
	i.iku_active,
	tg.id as target_id,
	tg.target,
	tg.satuan,
	tg.tahun,
	COALESCE(sov.is_hide, 0) as is_hide
	FROM tb_sasaran_opd so
	INNER JOIN tb_pohon_kinerja pk ON so.pokin_id = pk.id
	LEFT JOIN tb_sasaran_opd_view sov ON pk.id = sov.id_pokin
	LEFT JOIN tb_indikator_matrix i ON so.id = i.sasaran_opd_id AND i.jenis = 'renstra'
	LEFT JOIN tb_target tg ON i.kode_indikator = tg.indikator_id
	WHERE pk.kode_opd = ?
	AND so.tahun_awal = ?
	AND so.tahun_akhir = ?
	AND so.jenis_periode = ?
	AND (tg.tahun IS NULL OR (CAST(tg.tahun AS SIGNED) BETWEEN CAST(? AS SIGNED) AND CAST(? AS SIGNED)))
	`

	// Map untuk menyimpan hasil
	ikuMap := make(map[string]*domain.Indikator)

	// Fungsi helper untuk membuat target kosong
	createEmptyTargets := func(indikatorId string, tahunAwal, tahunAkhir string) []domain.Target {
		tahunAwalInt, _ := strconv.Atoi(tahunAwal)
		tahunAkhirInt, _ := strconv.Atoi(tahunAkhir)
		var targets []domain.Target

		for tahun := tahunAwalInt; tahun <= tahunAkhirInt; tahun++ {
			tahunStr := strconv.Itoa(tahun)
			targets = append(targets, domain.Target{
				Id:          "-",
				IndikatorId: indikatorId,
				Target:      "",
				Satuan:      "",
				Tahun:       tahunStr,
			})
		}
		return targets
	}

	// Fungsi helper untuk memproses rows
	processRows := func(rows *sql.Rows) error {
		for rows.Next() {
			var (
				jenis                        string
				parentId, namaParent         sql.NullString
				indikatorId, namaIndikator   sql.NullString
				definisiOperasional          sql.NullString
				rumusPerhitungan, sumberData sql.NullString
				ikuActive                    sql.NullBool
				targetId                     sql.NullString
				target                       sql.NullString
				satuan                       sql.NullString
				tahun                        sql.NullString
				isHide                       sql.NullBool
			)
			err := rows.Scan(
				&jenis,
				&parentId,
				&namaParent,
				&indikatorId,
				&namaIndikator,
				&definisiOperasional,
				&rumusPerhitungan,
				&sumberData,
				&ikuActive,
				&targetId,
				&target,
				&satuan,
				&tahun,
				&isHide,
			)
			if err != nil {
				return err
			}

			// iku active / not
			active := ikuActive.Valid && ikuActive.Bool
			hide := isHide.Valid && isHide.Bool

			// Skip jika indikatorId NULL
			if !indikatorId.Valid {
				continue
			}

			// Buat key untuk map
			key := fmt.Sprintf("%s-%s-%s", jenis,
				helper.GetNullStringValue(parentId),
				indikatorId.String)

			// Cek apakah indikator sudah ada di map
			iku, exists := ikuMap[key]
			if !exists {
				// Buat array target kosong untuk semua tahun
				emptyTargets := createEmptyTargets(indikatorId.String, tahunAwal, tahunAkhir)

				iku = &domain.Indikator{
					Id:                  indikatorId.String,
					AsalIku:             jenis,
					ParentOpdId:         helper.GetNullStringValue(parentId),
					ParentName:          helper.GetNullStringValue(namaParent),
					Indikator:           helper.GetNullStringValue(namaIndikator),
					DefinisiOperasional: definisiOperasional,
					RumusPerhitungan:    rumusPerhitungan,
					SumberData:          sumberData,
					TahunAwal:           tahunAwal,
					TahunAkhir:          tahunAkhir,
					JenisPeriode:        jenisPeriode,
					Target:              emptyTargets,
					IkuActive:           active,
					IsHide:              hide,
				}
				ikuMap[key] = iku
			}

			// Update target jika ada
			if targetId.Valid && tahun.Valid && target.Valid {
				tahunInt, _ := strconv.Atoi(tahun.String)
				tahunAwalInt, _ := strconv.Atoi(tahunAwal)
				idx := tahunInt - tahunAwalInt

				if idx >= 0 && idx < len(iku.Target) {
					iku.Target[idx] = domain.Target{
						Id:          targetId.String,
						IndikatorId: indikatorId.String,
						Target:      target.String,
						Satuan:      helper.GetNullStringValue(satuan),
						Tahun:       tahun.String,
					}
				}
			}
		}
		return nil
	}

	// Proses rows tujuan dan sasaran
	rowsTujuan, err := tx.QueryContext(ctx, scriptTujuan,
		kodeOpd, tahunAwal, tahunAkhir, jenisPeriode, tahunAwal, tahunAkhir)
	if err != nil {
		return nil, err
	}
	defer rowsTujuan.Close()
	if err := processRows(rowsTujuan); err != nil {
		return nil, err
	}

	rowsSasaran, err := tx.QueryContext(ctx, scriptSasaran,
		kodeOpd, tahunAwal, tahunAkhir, jenisPeriode, tahunAwal, tahunAkhir)
	if err != nil {
		return nil, err
	}
	defer rowsSasaran.Close()
	if err := processRows(rowsSasaran); err != nil {
		return nil, err
	}

	// Convert map ke slice
	var result []domain.Indikator
	for _, iku := range ikuMap {
		// Sort target berdasarkan tahun
		sort.Slice(iku.Target, func(i, j int) bool {
			tahunI, _ := strconv.Atoi(iku.Target[i].Tahun)
			tahunJ, _ := strconv.Atoi(iku.Target[j].Tahun)
			return tahunI < tahunJ
		})
		result = append(result, *iku)
	}

	// Sort hasil berdasarkan jenis (Tujuan OPD dulu) dan indikator ASC
	sort.Slice(result, func(i, j int) bool {
		// Jika jenis berbeda, Tujuan OPD harus di depan
		if result[i].AsalIku != result[j].AsalIku {
			return result[i].AsalIku == "Tujuan OPD"
		}
		// Jika jenis sama, urutkan berdasarkan indikator ASC
		return result[i].Indikator < result[j].Indikator
	})

	return result, nil
}

func (repository *IkuRepositoryImpl) FindAllIkuOpdOld(ctx context.Context, tx *sql.Tx, kodeOpd string, tahunAwal string, tahunAkhir string) ([]domain.Indikator, error) {
	// Query untuk mengambil indikator dari tujuan OPD
	scriptTujuan := `
       SELECT
		'Tujuan OPD' as jenis,
		t.id as parent_id,
		t.tujuan as nama_parent,
		i.id as indikator_id,
		i.indikator,
		COALESCE(i.rumus_perhitungan, '') as rumus_perhitungan,
		COALESCE(i.sumber_data, '') as sumber_data,
		i.iku_active,
		tg.id as target_id,
		tg.target,
		tg.satuan,
		tg.tahun
		FROM tb_tujuan_opd t
		LEFT JOIN tb_indikator i ON t.id = i.tujuan_opd_id
		LEFT JOIN tb_target tg ON i.id = tg.indikator_id
		WHERE t.kode_opd = ?
		AND t.tahun_awal = ?
		AND t.tahun_akhir = ?
		AND (tg.tahun IS NULL OR (CAST(tg.tahun AS SIGNED) BETWEEN CAST(? AS SIGNED) AND CAST(? AS SIGNED)))
    `

	// Query untuk mengambil indikator dari sasaran OPD
	scriptSasaran := `
	SELECT
		'Sasaran OPD' as jenis,
		so.id as parent_id,
		so.nama_sasaran_opd as nama_parent,
		i.id as indikator_id,
		i.indikator,
		COALESCE(i.rumus_perhitungan, '') as rumus_perhitungan,
		COALESCE(i.sumber_data, '') as sumber_data,
		i.iku_active,
		tg.id as target_id,
		tg.target,
		tg.satuan,
		tg.tahun
		FROM tb_sasaran_opd so
		INNER JOIN tb_pohon_kinerja pk ON so.pokin_id = pk.id
		LEFT JOIN tb_indikator i ON so.id = i.sasaran_opd_id
		LEFT JOIN tb_target tg ON i.id = tg.indikator_id
		WHERE pk.kode_opd = ?
		AND so.tahun_awal = ?
		AND so.tahun_akhir = ?
		AND (tg.tahun IS NULL OR (CAST(tg.tahun AS SIGNED) BETWEEN CAST(? AS SIGNED) AND CAST(? AS SIGNED)))
		`

	// Map untuk menyimpan hasil
	ikuMap := make(map[string]*domain.Indikator)

	// Fungsi helper untuk membuat target kosong
	createEmptyTargets := func(indikatorId string, tahunAwal, tahunAkhir string) []domain.Target {
		tahunAwalInt, _ := strconv.Atoi(tahunAwal)
		tahunAkhirInt, _ := strconv.Atoi(tahunAkhir)
		var targets []domain.Target

		for tahun := tahunAwalInt; tahun <= tahunAkhirInt; tahun++ {
			tahunStr := strconv.Itoa(tahun)
			targets = append(targets, domain.Target{
				Id:          "-",
				IndikatorId: indikatorId,
				Target:      "",
				Satuan:      "",
				Tahun:       tahunStr,
			})
		}
		return targets
	}

	// Fungsi helper untuk memproses rows
	processRows := func(rows *sql.Rows) error {
		for rows.Next() {
			var (
				jenis                        string
				parentId, namaParent         sql.NullString
				indikatorId, namaIndikator   sql.NullString
				rumusPerhitungan, sumberData sql.NullString
				ikuActive                    sql.NullBool
				targetId                     sql.NullString
				target                       sql.NullString
				satuan                       sql.NullString
				tahun                        sql.NullString
			)
			err := rows.Scan(
				&jenis,
				&parentId,
				&namaParent,
				&indikatorId,
				&namaIndikator,
				&rumusPerhitungan,
				&sumberData,
				&ikuActive,
				&targetId,
				&target,
				&satuan,
				&tahun,
			)
			if err != nil {
				return err
			}

			// iku active / not
			active := ikuActive.Valid && ikuActive.Bool

			// Skip jika indikatorId NULL
			if !indikatorId.Valid {
				continue
			}

			// Buat key untuk map
			key := fmt.Sprintf("%s-%s-%s", jenis,
				helper.GetNullStringValue(parentId),
				indikatorId.String)

			// Cek apakah indikator sudah ada di map
			iku, exists := ikuMap[key]
			if !exists {
				// Buat array target kosong untuk semua tahun
				emptyTargets := createEmptyTargets(indikatorId.String, tahunAwal, tahunAkhir)

				iku = &domain.Indikator{
					Id:               indikatorId.String,
					AsalIku:          jenis,
					ParentOpdId:      helper.GetNullStringValue(parentId),
					ParentName:       helper.GetNullStringValue(namaParent),
					Indikator:        helper.GetNullStringValue(namaIndikator),
					RumusPerhitungan: rumusPerhitungan,
					SumberData:       sumberData,
					TahunAwal:        tahunAwal,
					TahunAkhir:       tahunAkhir,
					JenisPeriode:     "RENSTRA",
					Target:           emptyTargets,
					IkuActive:        active,
				}
				ikuMap[key] = iku
			}

			// Update target jika ada
			if targetId.Valid && tahun.Valid && target.Valid {
				tahunInt, _ := strconv.Atoi(tahun.String)
				tahunAwalInt, _ := strconv.Atoi(tahunAwal)
				idx := tahunInt - tahunAwalInt

				if idx >= 0 && idx < len(iku.Target) {
					iku.Target[idx] = domain.Target{
						Id:          targetId.String,
						IndikatorId: indikatorId.String,
						Target:      target.String,
						Satuan:      helper.GetNullStringValue(satuan),
						Tahun:       tahun.String,
					}
				}
			}
		}
		return nil
	}

	// Proses rows tujuan dan sasaran
	rowsTujuan, err := tx.QueryContext(ctx, scriptTujuan,
		kodeOpd, tahunAwal, tahunAkhir, tahunAwal, tahunAkhir)
	if err != nil {
		return nil, err
	}
	defer rowsTujuan.Close()
	if err := processRows(rowsTujuan); err != nil {
		return nil, err
	}

	rowsSasaran, err := tx.QueryContext(ctx, scriptSasaran,
		kodeOpd, tahunAwal, tahunAkhir, tahunAwal, tahunAkhir)
	if err != nil {
		return nil, err
	}
	defer rowsSasaran.Close()
	if err := processRows(rowsSasaran); err != nil {
		return nil, err
	}

	// Convert map ke slice
	var result []domain.Indikator
	for _, iku := range ikuMap {
		// Sort target berdasarkan tahun
		sort.Slice(iku.Target, func(i, j int) bool {
			tahunI, _ := strconv.Atoi(iku.Target[i].Tahun)
			tahunJ, _ := strconv.Atoi(iku.Target[j].Tahun)
			return tahunI < tahunJ
		})
		result = append(result, *iku)
	}

	// Sort hasil berdasarkan jenis (Tujuan OPD dulu) dan indikator ASC
	sort.Slice(result, func(i, j int) bool {
		// Jika jenis berbeda, Tujuan OPD harus di depan
		if result[i].AsalIku != result[j].AsalIku {
			return result[i].AsalIku == "Tujuan OPD"
		}
		// Jika jenis sama, urutkan berdasarkan indikator ASC
		return result[i].Indikator < result[j].Indikator
	})

	return result, nil
}

// ═══════════════════════════════════════════════════════════════════
// V2 — FindAllPemdaByTematikTahun
// IKU pemda: indikator dari tujuan + sasaran pemda,
// difilter berdasarkan tematik.tahun = tahun (bukan range periode).
// ═══════════════════════════════════════════════════════════════════
func (repository *IkuRepositoryImpl) FindAllPemdaByTematikTahun(
	ctx context.Context, tx *sql.Tx, tahun, jenisPeriode, jenisTarget string,
) ([]domain.Indikator, error) {
	query := `
WITH tematik_v2 AS (
    SELECT id, nama_pohon, tahun
    FROM tb_pohon_kinerja
    WHERE level_pohon = 0
      AND tahun = ?
),
indikator_tujuan AS (
    SELECT
        i.kode_indikator AS indikator_id,
        i.indikator,
        i.rumus_perhitungan,
        i.sumber_data,
        i.created_at AS indikator_created_at,
        i.iku_active,
        t.id AS target_id,
        t.target,
        t.satuan,
        t.tahun AS target_tahun,
        'Tujuan Pemda' AS sumber,
        tp.id AS parent_id,
        tp.tujuan_pemda AS parent_name,
        tp.tahun_awal_periode,
        tp.tahun_akhir_periode,
        tp.jenis_periode,
        COALESCE(pk_tematik.is_active, false) AS is_active,
        true AS is_exists,
        COALESCE(tpv.is_hide, 0) AS is_hide
    FROM tb_indikator_matrix_pemda i
    INNER JOIN tb_tujuan_pemda tp ON i.tujuan_pemda_id = tp.id
    INNER JOIN tematik_v2 pk_tematik ON tp.tematik_id = pk_tematik.id
    LEFT JOIN tb_target_pemda t ON t.kode_indikator = i.kode_indikator AND t.jenis = ?
    LEFT JOIN tb_tujuan_pemda_view tpv ON tp.id = tpv.id_tujuan_pemda
    WHERE tp.jenis_periode = ?
      AND i.jenis = 'renstra'
),
indikator_sasaran AS (
    SELECT
        i.kode_indikator AS indikator_id,
        i.indikator,
        i.rumus_perhitungan,
        i.sumber_data,
        i.created_at AS indikator_created_at,
        i.iku_active,
        t.id AS target_id,
        t.target,
        t.satuan,
        t.tahun AS target_tahun,
        'Sasaran Pemda' AS sumber,
        sp.id AS parent_id,
        sp.sasaran_pemda AS parent_name,
        sp.tahun_awal,
        sp.tahun_akhir,
        sp.jenis_periode,
        CASE
            WHEN pk_subtematik.id IS NULL THEN false
            ELSE COALESCE(pk_subtematik.is_active, false)
        END AS is_active,
        true AS is_exists,
        COALESCE(tpv.is_hide, 0) AS is_hide
    FROM tb_indikator_matrix_pemda i
    INNER JOIN tb_sasaran_pemda sp ON i.sasaran_pemda_id = sp.id
    INNER JOIN tb_pohon_kinerja pk_subtematik ON sp.subtema_id = pk_subtematik.id
    LEFT JOIN tb_pohon_kinerja pk_anc1 ON pk_anc1.id = pk_subtematik.parent
    LEFT JOIN tb_pohon_kinerja pk_anc2 ON pk_anc2.id = pk_anc1.parent
    LEFT JOIN tb_pohon_kinerja pk_anc3 ON pk_anc3.id = pk_anc2.parent
    INNER JOIN tematik_v2 tm ON (
        (pk_anc1.level_pohon = 0 AND pk_anc1.id = tm.id)
        OR (pk_anc2.level_pohon = 0 AND pk_anc2.id = tm.id)
        OR (pk_anc3.level_pohon = 0 AND pk_anc3.id = tm.id)
    )
    LEFT JOIN tb_tujuan_pemda tp2 ON sp.tujuan_pemda_id = tp2.id
    LEFT JOIN tb_tujuan_pemda_view tpv ON tp2.id = tpv.id_tujuan_pemda
    LEFT JOIN tb_target_pemda t ON t.kode_indikator = i.kode_indikator AND t.jenis = ?
    WHERE sp.jenis_periode = ?
      AND i.jenis = 'renstra'
)
SELECT * FROM (
    SELECT * FROM indikator_tujuan
    UNION ALL
    SELECT * FROM indikator_sasaran
) combined
WHERE indikator IS NOT NULL
ORDER BY indikator_created_at ASC`

	// jenisTarget dipakai 2x: sekali untuk tujuan, sekali untuk sasaran
	rows, err := tx.QueryContext(ctx, query, tahun, jenisTarget, jenisPeriode, jenisTarget, jenisPeriode)
	if err != nil {
		return nil, fmt.Errorf("FindAllPemdaByTematikTahun: %w", err)
	}
	defer rows.Close()

	indikatorMap := make(map[string]*domain.Indikator)
	for rows.Next() {
		var (
			indikatorId        sql.NullString
			indikator          sql.NullString
			rumusPerhitungan   sql.NullString
			sumberData         sql.NullString
			indikatorCreatedAt sql.NullTime
			ikuActive          bool
			targetId           sql.NullInt64
			target             sql.NullString
			satuan             sql.NullString
			targetTahun        sql.NullString
			sumber             string
			parentId           sql.NullInt64
			parentName         sql.NullString
			tahunAwal          string
			tahunAkhir         string
			jenisPeriodeData   string
			isActive           bool
			isExists           bool
			isHide             sql.NullBool
		)
		err := rows.Scan(
			&indikatorId, &indikator, &rumusPerhitungan, &sumberData,
			&indikatorCreatedAt, &ikuActive,
			&targetId, &target, &satuan, &targetTahun,
			&sumber, &parentId, &parentName,
			&tahunAwal, &tahunAkhir, &jenisPeriodeData,
			&isActive, &isExists, &isHide,
		)
		if err != nil {
			return nil, err
		}
		if !indikator.Valid || !indikatorId.Valid || !isExists {
			continue
		}
		item, exists := indikatorMap[indikatorId.String]
		if !exists {
			tahunAwalInt, _ := strconv.Atoi(tahunAwal)
			tahunAkhirInt, _ := strconv.Atoi(tahunAkhir)
			var targets []domain.Target
			for y := tahunAwalInt; y <= tahunAkhirInt; y++ {
				targets = append(targets, domain.Target{
					Id: "-", IndikatorId: indikatorId.String,
					Target: "", Satuan: "", Tahun: strconv.Itoa(y),
				})
			}
			item = &domain.Indikator{
				Id: indikatorId.String, Indikator: indikator.String,
				RumusPerhitungan: rumusPerhitungan, SumberData: sumberData,
				CreatedAt: indikatorCreatedAt.Time, Sumber: sumber,
				ParentId: int(parentId.Int64), ParentName: parentName.String,
				Target: targets, IsActive: isActive, IkuActive: ikuActive,
				IsHide: isHide.Valid && isHide.Bool,
			}
			indikatorMap[indikatorId.String] = item
		}
		if targetId.Valid && targetTahun.Valid {
			tahunInt, _ := strconv.Atoi(targetTahun.String)
			tahunAwalInt, _ := strconv.Atoi(tahunAwal)
			idx := tahunInt - tahunAwalInt
			if idx >= 0 && idx < len(item.Target) {
				item.Target[idx] = domain.Target{
					Id:          strconv.FormatInt(targetId.Int64, 10),
					IndikatorId: indikatorId.String,
					Target:      target.String, Satuan: satuan.String,
					Tahun: targetTahun.String,
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := make([]domain.Indikator, 0, len(indikatorMap))
	for _, item := range indikatorMap {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CreatedAt.Equal(result[j].CreatedAt) {
			return result[i].Indikator < result[j].Indikator
		}
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result, nil
}

func (repository *IkuRepositoryImpl) UpdateIkuActive(ctx context.Context, tx *sql.Tx, indikatorId string, ikuActive bool) (int64, error) {
	script := `UPDATE tb_indikator SET iku_active = ? WHERE id = ?`

	result, err := tx.ExecContext(ctx, script, ikuActive, indikatorId)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

func (repository *IkuRepositoryImpl) UpdateIkuOpdActive(ctx context.Context, tx *sql.Tx, indikatorId string, ikuActive bool) (int64, error) {
	script := `UPDATE tb_indikator_matrix SET iku_active = ? WHERE kode_indikator = ?`

	result, err := tx.ExecContext(ctx, script, ikuActive, indikatorId)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

func (repository *IkuRepositoryImpl) FindAllIkuRenja(ctx context.Context, tx *sql.Tx, kodeOpd string, tahun string, jenisPeriode string, jenisIndikator string) ([]domain.Indikator, error) {
	// Renja: tujuan/sasaran yang periode-nya mencakup tahun; indikator hanya jika ada target di tb_target untuk tahun tersebut.
	scriptTujuan := `
       SELECT 
	'Tujuan OPD' as jenis,
	t.id as parent_id,
	t.tujuan as nama_parent,
	i.kode_indikator as indikator_id,
	i.indikator,
	COALESCE(i.definisi_operasional, '') as definisi_operasional,
	COALESCE(i.rumus_perhitungan, '') as rumus_perhitungan,
	COALESCE(i.sumber_data, '') as sumber_data,
	i.iku_active,
	tg.id as target_id,
	tg.target,
	tg.satuan,
	tg.tahun,
	false as is_hide
	FROM tb_tujuan_opd t
	INNER JOIN tb_indikator_matrix i ON t.id = i.tujuan_opd_id AND i.jenis = ?
	INNER JOIN tb_target tg ON i.kode_indikator = tg.indikator_id AND tg.tahun = ?
	WHERE t.kode_opd = ?
	AND t.jenis_periode = ?
	AND CAST(t.tahun_awal AS SIGNED) <= CAST(? AS SIGNED)
	AND CAST(t.tahun_akhir AS SIGNED) >= CAST(? AS SIGNED)
    `
	scriptSasaran := `
	SELECT 
	'Sasaran OPD' as jenis,
	so.id as parent_id,
	so.nama_sasaran_opd as nama_parent,
	i.kode_indikator as indikator_id,
	i.indikator,
	COALESCE(i.definisi_operasional, '') as definisi_operasional,
	COALESCE(i.rumus_perhitungan, '') as rumus_perhitungan,
	COALESCE(i.sumber_data, '') as sumber_data,
	i.iku_active,
	tg.id as target_id,
	tg.target,
	tg.satuan,
	tg.tahun,
	COALESCE(sov.is_hide, 0) as is_hide
	FROM tb_sasaran_opd so
	INNER JOIN tb_pohon_kinerja pk ON so.pokin_id = pk.id
	LEFT JOIN tb_sasaran_opd_view sov ON pk.id = sov.id_pokin
	INNER JOIN tb_indikator_matrix i ON so.id = i.sasaran_opd_id AND i.jenis = ?
	INNER JOIN tb_target tg ON i.kode_indikator = tg.indikator_id AND tg.tahun = ?
	WHERE pk.kode_opd = ?
	AND so.jenis_periode = ?
	AND CAST(so.tahun_awal AS SIGNED) <= CAST(? AS SIGNED)
	AND CAST(so.tahun_akhir AS SIGNED) >= CAST(? AS SIGNED)
	`
	ikuMap := make(map[string]*domain.Indikator)
	processRows := func(rows *sql.Rows) error {
		for rows.Next() {
			var (
				jenis                        string
				parentId, namaParent         sql.NullString
				indikatorId, namaIndikator   sql.NullString
				definisiOperasional          sql.NullString
				rumusPerhitungan, sumberData sql.NullString
				ikuActive                    sql.NullBool
				targetId                     sql.NullString
				target                       sql.NullString
				satuan                       sql.NullString
				tahunTarget                  sql.NullString
				isHide                       sql.NullBool
			)
			err := rows.Scan(
				&jenis,
				&parentId,
				&namaParent,
				&indikatorId,
				&namaIndikator,
				&definisiOperasional,
				&rumusPerhitungan,
				&sumberData,
				&ikuActive,
				&targetId,
				&target,
				&satuan,
				&tahunTarget,
				&isHide,
			)
			if err != nil {
				return err
			}
			active := ikuActive.Valid && ikuActive.Bool
			hide := isHide.Valid && isHide.Bool
			if !indikatorId.Valid || !targetId.Valid || !tahunTarget.Valid {
				continue
			}
			key := fmt.Sprintf("%s-%s-%s", jenis,
				helper.GetNullStringValue(parentId),
				indikatorId.String)
			tg := domain.Target{
				Id:          targetId.String,
				IndikatorId: indikatorId.String,
				Target:      helper.GetNullStringValue(target),
				Satuan:      helper.GetNullStringValue(satuan),
				Tahun:       tahunTarget.String,
			}
			ikuRow, exists := ikuMap[key]
			if !exists {
				ikuRow = &domain.Indikator{
					Id:               indikatorId.String,
					KodeIndikator:    indikatorId.String,
					AsalIku:          jenis,
					ParentOpdId:      helper.GetNullStringValue(parentId),
					ParentName:       helper.GetNullStringValue(namaParent),
					Indikator:        helper.GetNullStringValue(namaIndikator),
					RumusPerhitungan: rumusPerhitungan,
					SumberData:       sumberData,
					TahunAwal:        tahun,
					TahunAkhir:       tahun,
					JenisPeriode:     jenisPeriode,
					Jenis:            jenisIndikator,
					Target:           []domain.Target{tg},
					IkuActive:        active,
					IsHide:           hide,
				}
				ikuRow.DefinisiOperasional = definisiOperasional
				ikuMap[key] = ikuRow
				continue
			}
			if len(ikuRow.Target) > 0 {
				ikuRow.Target[0] = tg
			} else {
				ikuRow.Target = []domain.Target{tg}
			}
		}
		return nil
	}
	args := []any{jenisIndikator, tahun, kodeOpd, jenisPeriode, tahun, tahun}
	rowsTujuan, err := tx.QueryContext(ctx, scriptTujuan, args...)
	if err != nil {
		return nil, err
	}
	defer rowsTujuan.Close()
	if err := processRows(rowsTujuan); err != nil {
		return nil, err
	}
	rowsSasaran, err := tx.QueryContext(ctx, scriptSasaran, args...)
	if err != nil {
		return nil, err
	}
	defer rowsSasaran.Close()
	if err := processRows(rowsSasaran); err != nil {
		return nil, err
	}
	var result []domain.Indikator
	for _, ikuRow := range ikuMap {
		result = append(result, *ikuRow)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].AsalIku != result[j].AsalIku {
			return result[i].AsalIku == "Tujuan OPD"
		}
		return result[i].Indikator < result[j].Indikator
	})
	return result, nil
}

func (repository *IkuRepositoryImpl) FindTargetByJenisTargetAndKodeIndikators(
	ctx context.Context, tx *sql.Tx,
	tahun, jenisTarget string, kodeIndikators []string,
) (map[string][]domain.Target, error) {
	const op = "iku_repository.FindTargetByJenisTargetAndKodeIndikators"

	if len(kodeIndikators) == 0 {
		return map[string][]domain.Target{}, nil
	}

	baseQuery := `
	    SELECT tr.id,
		   tr.indikator_id,
		   tr.target,
		   tr.satuan,
		   tr.jenis,
	           tr.tahun
	    FROM tb_target tr
	    WHERE tr.jenis = ? AND tr.tahun = ?
 	    AND tr.indikator_id IN (?)
	`
	query, args := helper.BuildInQueryString(baseQuery, kodeIndikators)
	args = append([]any{jenisTarget, tahun}, args...)

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}
	defer rows.Close()

	results := make(map[string][]domain.Target)
	for rows.Next() {
		var kodeIndikator string
		var target domain.Target
		err := rows.Scan(
			&target.Id,
			&kodeIndikator,
			&target.Target,
			&target.Satuan,
			&target.Jenis,
			&target.Tahun,
		)
		if err != nil {
			return map[string][]domain.Target{}, err
		}
		results[kodeIndikator] = append(results[kodeIndikator], target)
	}
	return results, nil
}
