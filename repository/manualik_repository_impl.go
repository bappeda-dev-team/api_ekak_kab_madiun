package repository

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/model/domain"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

type ManualIKRepositoryImpl struct {
}

func NewManualIKRepositoryImpl() *ManualIKRepositoryImpl {
	return &ManualIKRepositoryImpl{}
}

func (repository *ManualIKRepositoryImpl) Create(ctx context.Context, tx *sql.Tx, manualik domain.ManualIK) (domain.ManualIK, error) {
	script := `INSERT INTO tb_manual_ik (
        id, indikator_id, perspektif, tujuan_rekin, definisi, key_activities, 
        formula, jenis_indikator, kinerja, penduduk, spasial,
        unit_penanggung_jawab, unit_penyedia_data, sumber_data,
        jangka_waktu_awal, jangka_waktu_akhir, periode_pelaporan, aspek
    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, script,
		manualik.Id,
		manualik.IndikatorId,
		manualik.Perspektif,
		manualik.TujuanRekin,
		manualik.Definisi,
		manualik.KeyActivities,
		manualik.Formula,
		manualik.JenisIndikator,
		manualik.Kinerja,
		manualik.Penduduk,
		manualik.Spatial,
		manualik.UnitPenanggungJawab,
		manualik.UnitPenyediaData,
		manualik.SumberData,
		manualik.JangkaWaktuAwal,
		manualik.JangkaWaktuAkhir,
		manualik.PeriodePelaporan,
		manualik.Aspek,
	)
	if err != nil {
		return manualik, err
	}

	return manualik, nil
}

func (repository *ManualIKRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, manualik domain.ManualIK) (domain.ManualIK, error) {
	script := `UPDATE tb_manual_ik SET 
        perspektif = ?, 
        tujuan_rekin = ?,
        definisi = ?,
        key_activities = ?,
        formula = ?,
        jenis_indikator = ?,
        kinerja = ?,
        penduduk = ?,
        spasial = ?,
        unit_penanggung_jawab = ?,
        unit_penyedia_data = ?,
        sumber_data = ?,
        jangka_waktu_awal = ?,
        jangka_waktu_akhir = ?,
        periode_pelaporan = ?,
	aspek = ?
    WHERE indikator_id = ?`

	_, err := tx.ExecContext(ctx, script,
		manualik.Perspektif,
		manualik.TujuanRekin,
		manualik.Definisi,
		manualik.KeyActivities,
		manualik.Formula,
		manualik.JenisIndikator,
		manualik.Kinerja,
		manualik.Penduduk,
		manualik.Spatial,
		manualik.UnitPenanggungJawab,
		manualik.UnitPenyediaData,
		manualik.SumberData,
		manualik.JangkaWaktuAwal,
		manualik.JangkaWaktuAkhir,
		manualik.PeriodePelaporan,
		manualik.Aspek,
		manualik.IndikatorId,
	)
	if err != nil {
		return manualik, err
	}

	// Ambil data yang baru diupdate menggunakan SELECT
	script = `SELECT id, indikator_id, perspektif, tujuan_rekin, definisi, key_activities, 
        formula, jenis_indikator, kinerja, penduduk, spasial,
        unit_penanggung_jawab, unit_penyedia_data, sumber_data,
        jangka_waktu_awal, jangka_waktu_akhir, periode_pelaporan , COALESCE(aspek, '') AS aspek

        FROM tb_manual_ik WHERE indikator_id = ?`

	var result domain.ManualIK
	err = tx.QueryRowContext(ctx, script, manualik.IndikatorId).Scan(
		&result.Id,
		&result.IndikatorId,
		&result.Perspektif,
		&result.TujuanRekin,
		&result.Definisi,
		&result.KeyActivities,
		&result.Formula,
		&result.JenisIndikator,
		&result.Kinerja,
		&result.Penduduk,
		&result.Spatial,
		&result.UnitPenanggungJawab,
		&result.UnitPenyediaData,
		&result.SumberData,
		&result.JangkaWaktuAwal,
		&result.JangkaWaktuAkhir,
		&result.PeriodePelaporan,
		&result.Aspek,
	)
	if err != nil {
		return manualik, err
	}

	return result, nil
}

func (repository *ManualIKRepositoryImpl) GetManualIK(ctx context.Context, tx *sql.Tx, indikatorId string) ([]domain.ManualIK, error) {
	script := `SELECT 
        id, indikator_id, perspektif, tujuan_rekin, definisi, key_activities, 
        formula, jenis_indikator, kinerja, penduduk, spasial,
        unit_penanggung_jawab, unit_penyedia_data, sumber_data,
        jangka_waktu_awal, jangka_waktu_akhir, periode_pelaporan, COALESCE(aspek, '') AS aspek
        FROM tb_manual_ik WHERE indikator_id = ?`

	rows, err := tx.QueryContext(ctx, script, indikatorId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var manualIKs []domain.ManualIK
	for rows.Next() {
		var manualIK domain.ManualIK
		err := rows.Scan(
			&manualIK.Id,
			&manualIK.IndikatorId,
			&manualIK.Perspektif,
			&manualIK.TujuanRekin,
			&manualIK.Definisi,
			&manualIK.KeyActivities,
			&manualIK.Formula,
			&manualIK.JenisIndikator,
			&manualIK.Kinerja,
			&manualIK.Penduduk,
			&manualIK.Spatial,
			&manualIK.UnitPenanggungJawab,
			&manualIK.UnitPenyediaData,
			&manualIK.SumberData,
			&manualIK.JangkaWaktuAwal,
			&manualIK.JangkaWaktuAkhir,
			&manualIK.PeriodePelaporan,
			&manualIK.Aspek,
		)
		if err != nil {
			return nil, err
		}
		manualIKs = append(manualIKs, manualIK)
	}

	return manualIKs, nil
}

// GetRencanaKinerja mengambil data rencana kinerja dan indikator
// GetRencanaKinerja mengambil data rencana kinerja dan indikator
func (repository *ManualIKRepositoryImpl) GetRencanaKinerjaWithTarget(ctx context.Context, tx *sql.Tx, indikatorId string) (domain.Indikator, domain.RencanaKinerja, []domain.Target, domain.PohonKinerja, error) {
	// Query untuk mendapatkan indikator, rencana kinerja, dan pohon kinerja parent
	scriptIndikator := `
        SELECT 
            i.id, 
            i.rencana_kinerja_id, 
            i.indikator, 
            i.tahun,
            rk.id_pohon,
            rk.nama_rencana_kinerja,
            rk.tahun,
            rk.status_rencana_kinerja,
            rk.catatan,
            rk.kode_opd,
            rk.pegawai_id,
            pk.id as pohon_id,
            pk.nama_pohon,
            COALESCE(pk.parent, 0) as parent_id,
            COALESCE(pkp.nama_pohon, '') as parent_nama_pohon,
            COALESCE(pkp.jenis_pohon, '') as parent_jenis_pohon,
            COALESCE(pkp.level_pohon, 0) as parent_level_pohon
        FROM tb_indikator i
        JOIN tb_rencana_kinerja rk ON i.rencana_kinerja_id = rk.id
        LEFT JOIN tb_pohon_kinerja pk ON rk.id_pohon = pk.id
        LEFT JOIN tb_pohon_kinerja pkp ON pk.parent = pkp.id
        WHERE i.id = ?`

	var indikator domain.Indikator
	var rencanaKinerja domain.RencanaKinerja
	var pohonParent domain.PohonKinerja

	// Gunakan sql.NullInt64 dan sql.NullString untuk menangani nilai null
	var pohonId sql.NullInt64    // Tambahkan ini untuk pohon_id
	var pohonNama sql.NullString // Tambahkan ini untuk nama_pohon
	var parentId sql.NullInt64
	var parentNamaPohon sql.NullString
	var parentJenisPohon sql.NullString
	var parentLevelPohon sql.NullInt64

	err := tx.QueryRowContext(ctx, scriptIndikator, indikatorId).Scan(
		&indikator.Id,
		&indikator.RencanaKinerjaId,
		&indikator.Indikator,
		&indikator.Tahun,
		&rencanaKinerja.IdPohon,
		&rencanaKinerja.NamaRencanaKinerja,
		&rencanaKinerja.Tahun,
		&rencanaKinerja.StatusRencanaKinerja,
		&rencanaKinerja.Catatan,
		&rencanaKinerja.KodeOpd,
		&rencanaKinerja.PegawaiId,
		&pohonId,   // Ubah dari &pohonParent.Id
		&pohonNama, // Ubah dari &pohonParent.NamaPohon
		&parentId,
		&parentNamaPohon,
		&parentJenisPohon,
		&parentLevelPohon,
	)
	if err != nil && err != sql.ErrNoRows {
		return domain.Indikator{}, domain.RencanaKinerja{}, []domain.Target{}, domain.PohonKinerja{}, err
	}

	// Assign nilai jika valid
	if pohonId.Valid {
		pohonParent.Id = int(pohonId.Int64)
	}
	if pohonNama.Valid {
		pohonParent.NamaPohon = pohonNama.String
	}
	if parentId.Valid {
		pohonParent.Parent = int(parentId.Int64)
	}
	if parentNamaPohon.Valid {
		pohonParent.NamaPohonParent = parentNamaPohon.String
	}
	if parentJenisPohon.Valid {
		pohonParent.JenisPohon = parentJenisPohon.String
	}
	if parentLevelPohon.Valid {
		pohonParent.LevelPohon = int(parentLevelPohon.Int64)
	}

	// Query untuk target tetap sama
	scriptTarget := `
        SELECT 
            id, 
            indikator_id, 
            target, 
            satuan,
            tahun
        FROM tb_target 
        WHERE indikator_id = ?`

	rows, err := tx.QueryContext(ctx, scriptTarget, indikatorId)
	if err != nil {
		return domain.Indikator{}, domain.RencanaKinerja{}, nil, domain.PohonKinerja{}, err
	}
	defer rows.Close()

	var targets []domain.Target
	for rows.Next() {
		var target domain.Target
		err := rows.Scan(
			&target.Id,
			&target.IndikatorId,
			&target.Target,
			&target.Satuan,
			&target.Tahun,
		)
		if err != nil {
			return domain.Indikator{}, domain.RencanaKinerja{}, nil, domain.PohonKinerja{}, err
		}
		targets = append(targets, target)
	}

	return indikator, rencanaKinerja, targets, pohonParent, nil
}

func (repository *ManualIKRepositoryImpl) FindByIndikatorId(ctx context.Context, tx *sql.Tx, indikatorId string) (domain.ManualIK, error) {
	script := `SELECT 
        id, perspektif, tujuan_rekin, definisi, key_activities, 
        formula, jenis_indikator, kinerja, penduduk, spasial,
        unit_penanggung_jawab, unit_penyedia_data, sumber_data,
        jangka_waktu_awal, jangka_waktu_akhir, periode_pelaporan,
	COALESCE(aspek, '') AS aspek
        FROM tb_manual_ik WHERE indikator_id = ?`

	var manualIK domain.ManualIK
	err := tx.QueryRowContext(ctx, script, indikatorId).Scan(
		&manualIK.Id,
		&manualIK.Perspektif,
		&manualIK.TujuanRekin,
		&manualIK.Definisi,
		&manualIK.KeyActivities,
		&manualIK.Formula,
		&manualIK.JenisIndikator,
		&manualIK.Kinerja,
		&manualIK.Penduduk,
		&manualIK.Spatial,
		&manualIK.UnitPenanggungJawab,
		&manualIK.UnitPenyediaData,
		&manualIK.SumberData,
		&manualIK.JangkaWaktuAwal,
		&manualIK.JangkaWaktuAkhir,
		&manualIK.PeriodePelaporan,
		&manualIK.Aspek,
	)

	// Jika tidak ada data, kembalikan manual IK kosong
	if err == sql.ErrNoRows {
		return manualIK, nil
	}
	if err != nil {
		return manualIK, err
	}

	manualIK.IndikatorId = indikatorId
	return manualIK, nil
}

func (repository *ManualIKRepositoryImpl) FindManualIKSasaranOpdByIndikatorId(ctx context.Context, tx *sql.Tx, indikatorId string, tahun string) (domain.ManualIK, error) {
	var manualIK domain.ManualIK
	var indikator domain.Indikator

	// Query untuk data indikator dan rencana kinerja terlebih dahulu
	scriptIndikator := `
    SELECT 
        i.id as indikator_id,
        i.indikator,
        rk.nama_rencana_kinerja,
        rk.tahun_awal,
        rk.tahun_akhir,
        rk.jenis_periode
    FROM tb_indikator i
    JOIN tb_rencana_kinerja rk ON i.rencana_kinerja_id = rk.id
    WHERE i.id = ?`

	err := tx.QueryRowContext(ctx, scriptIndikator, indikatorId).Scan(
		&indikator.Id,
		&indikator.Indikator,
		&indikator.RencanaKinerja.NamaRencanaKinerja,
		&indikator.TahunAwal,
		&indikator.TahunAkhir,
		&indikator.JenisPeriode,
	)

	if err == sql.ErrNoRows {
		return manualIK, fmt.Errorf("indikator tidak ditemukan")
	}
	if err != nil {
		return manualIK, err
	}

	// Validasi tahun
	tahunInt, _ := strconv.Atoi(tahun)
	tahunAwalInt, _ := strconv.Atoi(indikator.TahunAwal)
	tahunAkhirInt, _ := strconv.Atoi(indikator.TahunAkhir)

	if tahunInt < tahunAwalInt || tahunInt > tahunAkhirInt {
		return manualIK, fmt.Errorf("tahun %s diluar range (%s-%s)",
			tahun, indikator.TahunAwal, indikator.TahunAkhir)
	}

	// Query untuk manual IK jika ada
	scriptManualIK := `
    SELECT 
        m.id,
        m.perspektif,
        m.tujuan_rekin,
        m.definisi,
        m.key_activities,
        m.formula,
        m.jenis_indikator,
        m.kinerja,
        m.penduduk,
        m.spasial,
        m.unit_penanggung_jawab,
        m.unit_penyedia_data,
        m.sumber_data,
        m.jangka_waktu_awal,
        m.jangka_waktu_akhir,
        m.periode_pelaporan,
	COALESCE(m.aspek, '') AS aspek
    FROM tb_manual_ik m
    WHERE m.indikator_id = ?`

	err = tx.QueryRowContext(ctx, scriptManualIK, indikatorId).Scan(
		&manualIK.Id,
		&manualIK.Perspektif,
		&manualIK.TujuanRekin,
		&manualIK.Definisi,
		&manualIK.KeyActivities,
		&manualIK.Formula,
		&manualIK.JenisIndikator,
		&manualIK.Kinerja,
		&manualIK.Penduduk,
		&manualIK.Spatial,
		&manualIK.UnitPenanggungJawab,
		&manualIK.UnitPenyediaData,
		&manualIK.SumberData,
		&manualIK.JangkaWaktuAwal,
		&manualIK.JangkaWaktuAkhir,
		&manualIK.PeriodePelaporan,
		&manualIK.Aspek,
	)

	// Jika manual IK tidak ditemukan, tetap lanjutkan dengan nilai default
	if err == sql.ErrNoRows {
		// Set nilai default untuk manual IK
		manualIK = domain.ManualIK{
			Id:                  0,
			IndikatorId:         indikatorId,
			Perspektif:          "",
			TujuanRekin:         "",
			Definisi:            "",
			KeyActivities:       "",
			Formula:             "",
			JenisIndikator:      "",
			Kinerja:             false,
			Penduduk:            false,
			Spatial:             false,
			UnitPenanggungJawab: "",
			UnitPenyediaData:    "",
			SumberData:          "",
			JangkaWaktuAwal:     "",
			JangkaWaktuAkhir:    "",
			PeriodePelaporan:    "",
			Aspek:               "",
		}
	} else if err != nil {
		return manualIK, err
	}

	// Query untuk target
	scriptTarget := `
    SELECT 
        target,
        satuan,
        tahun
    FROM tb_target 
    WHERE indikator_id = ? AND tahun = ?`

	var target domain.Target
	err = tx.QueryRowContext(ctx, scriptTarget, indikatorId, tahun).Scan(
		&target.Target,
		&target.Satuan,
		&target.Tahun,
	)

	// Jika target tidak ditemukan, buat target kosong
	if err == sql.ErrNoRows {
		target = domain.Target{
			IndikatorId: indikatorId,
			Target:      "",
			Satuan:      "",
			Tahun:       tahun,
		}
	} else if err != nil {
		return manualIK, err
	}

	// Set data indikator dan target
	indikator.Target = []domain.Target{target}
	manualIK.IndikatorId = indikatorId
	manualIK.DataIndikator = indikator

	return manualIK, nil
}

func (repository *ManualIKRepositoryImpl) DeleteByIndikatorId(ctx context.Context, tx *sql.Tx, indikatorId string) error {
	script := `DELETE FROM tb_manual_ik WHERE indikator_id = ?`
	_, err := tx.ExecContext(ctx, script, indikatorId)
	return err
}

func (repository *ManualIKRepositoryImpl) IsIndikatorExist(ctx context.Context, tx *sql.Tx, indikatorId string) (bool, error) {
	// Query untuk memeriksa keberadaan indikator di tabel manual_ik
	script := `SELECT COUNT(*) FROM tb_manual_ik WHERE indikator_id = ?`

	var count int
	err := tx.QueryRowContext(ctx, script, indikatorId).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("gagal memeriksa keberadaan indikator: %v", err)
	}

	// Mengembalikan true jika count > 0 (indikator ditemukan)
	return count > 0, nil
}

func (repository *ManualIKRepositoryImpl) CloneManualIK(ctx context.Context, tx *sql.Tx, indikatorIdLama string, indikatorIdBaru string) error {
	// Generate ID baru seperti di fungsi Create
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)
	idBaru := r.Intn(100000)

	script := `
		INSERT INTO tb_manual_ik (
			id, indikator_id, perspektif, tujuan_rekin, definisi, 
			key_activities, formula, jenis_indikator, kinerja, 
			penduduk, spasial, unit_penanggung_jawab, 
			unit_penyedia_data, sumber_data, jangka_waktu_awal, 
			jangka_waktu_akhir, periode_pelaporan, COALESCE(aspek, '') AS aspek
		)
		SELECT 
			?,
			?,
			perspektif,
			tujuan_rekin,
			definisi,
			key_activities,
			formula,
			jenis_indikator,
			kinerja,
			penduduk,
			spasial,
			unit_penanggung_jawab,
			unit_penyedia_data,
			sumber_data,
			jangka_waktu_awal,
			jangka_waktu_akhir,
			periode_pelaporan,
			aspek
		FROM tb_manual_ik
		WHERE indikator_id = ?
	`

	_, err := tx.ExecContext(ctx, script, idBaru, indikatorIdBaru, indikatorIdLama)
	if err != nil {
		return fmt.Errorf("gagal clone manual IK: %v", err)
	}

	return nil
}

func (repository *ManualIKRepositoryImpl) FindByIndikatorIds(
	ctx context.Context,
	tx *sql.Tx,
	indikatorIds []string,
) ([]domain.ManualIK, error) {

	if len(indikatorIds) == 0 {
		return []domain.ManualIK{}, nil
	}

	// build IN (?, ?, ?, ...)
	placeholders := make([]string, len(indikatorIds))
	args := make([]any, len(indikatorIds))

	for i, id := range indikatorIds {
		placeholders[i] = "?"
		args[i] = id
	}

	query := `
		SELECT
			id, indikator_id, perspektif, tujuan_rekin, definisi, key_activities,
			formula, jenis_indikator, kinerja, penduduk, spasial,
			unit_penanggung_jawab, unit_penyedia_data, sumber_data,
			jangka_waktu_awal, jangka_waktu_akhir, periode_pelaporan, COALESCE(aspek, '') AS aspek
		FROM tb_manual_ik
		WHERE indikator_id IN (` + strings.Join(placeholders, ",") + `)
	`

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.ManualIK

	for rows.Next() {
		var manualIK domain.ManualIK

		err := rows.Scan(
			&manualIK.Id,
			&manualIK.IndikatorId,
			&manualIK.Perspektif,
			&manualIK.TujuanRekin,
			&manualIK.Definisi,
			&manualIK.KeyActivities,
			&manualIK.Formula,
			&manualIK.JenisIndikator,
			&manualIK.Kinerja,
			&manualIK.Penduduk,
			&manualIK.Spatial,
			&manualIK.UnitPenanggungJawab,
			&manualIK.UnitPenyediaData,
			&manualIK.SumberData,
			&manualIK.JangkaWaktuAwal,
			&manualIK.JangkaWaktuAkhir,
			&manualIK.PeriodePelaporan,
			&manualIK.Aspek,
		)
		if err != nil {
			return nil, err
		}

		results = append(results, manualIK)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (repository *ManualIKRepositoryImpl) CreateBatch(ctx context.Context, tx *sql.Tx, manualIks []domain.ManualIK) error {
	if len(manualIks) == 0 {
		return nil
	}
	query := `
		INSERT INTO tb_manual_ik (
			indikator_id, perspektif, tujuan_rekin, definisi,
			key_activities, formula, jenis_indikator, kinerja,
			penduduk, spasial, unit_penanggung_jawab,
			unit_penyedia_data, sumber_data, jangka_waktu_awal,
			jangka_waktu_akhir, periode_pelaporan, COALESCE(aspek, '') AS aspek
		) VALUES
	`

	var placeholders []string
	var values []any

	for _, m := range manualIks {
		placeholders = append(placeholders, "(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)")

		values = append(values,
			m.IndikatorId,
			m.Perspektif,
			m.TujuanRekin,
			m.Definisi,
			m.KeyActivities,
			m.Formula,
			m.JenisIndikator,
			m.Kinerja,
			m.Penduduk,
			m.Spatial,
			m.UnitPenanggungJawab,
			m.UnitPenyediaData,
			m.SumberData,
			m.JangkaWaktuAwal,
			m.JangkaWaktuAkhir,
			m.PeriodePelaporan,
			m.Aspek,
		)
	}

	query += strings.Join(placeholders, ",")

	_, err := tx.ExecContext(ctx, query, values...)
	if err != nil {
		return fmt.Errorf("gagal batch insert manual IK: %w", err)
	}

	return nil
}

func (repository *ManualIKRepositoryImpl) FindByPegawai(
	ctx context.Context,
	tx *sql.Tx,
	nip string,
	kodeOpd string,
	tahun string,
) ([]domain.ManualIK, error) {
	script := `
		SELECT
			m.id,
			m.indikator_id,
			m.perspektif,
			m.tujuan_rekin,
			m.definisi,
			m.key_activities,
			m.formula,
			m.jenis_indikator,
			m.kinerja,
			m.penduduk,
			m.spasial,
			m.unit_penanggung_jawab,
			m.unit_penyedia_data,
			m.sumber_data,
			m.jangka_waktu_awal,
			m.jangka_waktu_akhir,
			m.periode_pelaporan,
			COALESCE(m.aspek, '') AS aspek
			i.id,
			i.rencana_kinerja_id,
			i.indikator,
			COALESCE(i.tahun, '') AS indikator_tahun,
			rk.nama_rencana_kinerja,
			COALESCE(rk.tahun, '') AS rk_tahun,
			COALESCE(rk.kode_opd, '') AS kode_opd,
			COALESCE(rk.pegawai_id, '') AS pegawai_id,
			COALESCE(pk.parent, 0) AS parent_id,
			COALESCE(pkp.nama_pohon, '') AS parent_nama_pohon,
			COALESCE(t.id, '') AS target_id,
			COALESCE(t.target, '') AS target_value,
			COALESCE(t.satuan, '') AS target_satuan,
			COALESCE(t.tahun, '') AS target_tahun
		FROM tb_rencana_kinerja rk
		INNER JOIN tb_indikator i ON i.rencana_kinerja_id = rk.id
		INNER JOIN tb_manual_ik m ON m.indikator_id = i.id
		LEFT JOIN tb_pohon_kinerja pk ON rk.id_pohon = pk.id
		LEFT JOIN tb_pohon_kinerja pkp ON pk.parent = pkp.id
		LEFT JOIN tb_target t ON t.indikator_id = i.id AND t.tahun = ?
		WHERE rk.pegawai_id = ?
		  AND rk.kode_opd = ?
		  AND rk.tahun = ?
		ORDER BY rk.id, i.id, m.id, t.id
	`

	rows, err := tx.QueryContext(ctx, script, tahun, nip, kodeOpd, tahun)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type manualKey struct {
		manualId    int
		indikatorId string
	}

	order := make([]manualKey, 0)
	resultMap := make(map[manualKey]domain.ManualIK)
	targetSeen := make(map[manualKey]map[string]bool)

	for rows.Next() {
		var (
			manualIK                                               domain.ManualIK
			indikatorId, rencanaKinerjaId, namaIndikator, indTahun string
			namaRekin, rkTahun, kodeOpdRow, pegawaiId              string
			parentId                                               int
			parentNamaPohon                                        string
			targetId, targetValue, targetSatuan, targetTahun       string
		)

		if scanErr := rows.Scan(
			&manualIK.Id,
			&manualIK.IndikatorId,
			&manualIK.Perspektif,
			&manualIK.TujuanRekin,
			&manualIK.Definisi,
			&manualIK.KeyActivities,
			&manualIK.Formula,
			&manualIK.JenisIndikator,
			&manualIK.Kinerja,
			&manualIK.Penduduk,
			&manualIK.Spatial,
			&manualIK.UnitPenanggungJawab,
			&manualIK.UnitPenyediaData,
			&manualIK.SumberData,
			&manualIK.JangkaWaktuAwal,
			&manualIK.JangkaWaktuAkhir,
			&manualIK.PeriodePelaporan,
			&manualIK.Aspek,
			&indikatorId,
			&rencanaKinerjaId,
			&namaIndikator,
			&indTahun,
			&namaRekin,
			&rkTahun,
			&kodeOpdRow,
			&pegawaiId,
			&parentId,
			&parentNamaPohon,
			&targetId,
			&targetValue,
			&targetSatuan,
			&targetTahun,
		); scanErr != nil {
			return nil, scanErr
		}

		key := manualKey{manualId: manualIK.Id, indikatorId: manualIK.IndikatorId}
		existing, exists := resultMap[key]
		if !exists {
			manualIK.DataIndikator = domain.Indikator{
				Id:               indikatorId,
				RencanaKinerjaId: rencanaKinerjaId,
				Indikator:        namaIndikator,
				Tahun:            indTahun,
				RencanaKinerja: domain.RencanaKinerja{
					Id:                 rencanaKinerjaId,
					NamaRencanaKinerja: namaRekin,
					Tahun:              rkTahun,
					KodeOpd:            kodeOpdRow,
					PegawaiId:          pegawaiId,
					PohonKinerjaParent: domain.PohonKinerja{
						Parent:          parentId,
						NamaPohonParent: parentNamaPohon,
					},
				},
			}
			resultMap[key] = manualIK
			order = append(order, key)
			existing = manualIK
			targetSeen[key] = make(map[string]bool)
		}

		if targetId != "" && !targetSeen[key][targetId] {
			targetSeen[key][targetId] = true
			ind := existing.DataIndikator
			ind.Target = append(ind.Target, domain.Target{
				Id:          targetId,
				IndikatorId: indikatorId,
				Target:      targetValue,
				Satuan:      targetSatuan,
				Tahun:       targetTahun,
			})
			existing.DataIndikator = ind
			resultMap[key] = existing
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	results := make([]domain.ManualIK, 0, len(order))
	for _, key := range order {
		results = append(results, resultMap[key])
	}

	return results, nil
}

func (repository *ManualIKRepositoryImpl) FindByRekinId(
	ctx context.Context,
	tx *sql.Tx,
	rekinId string,
) ([]domain.ManualIK, error) {
	script := `
		SELECT
			m.id,
			m.indikator_id,
			m.perspektif,
			m.tujuan_rekin,
			m.definisi,
			m.key_activities,
			m.formula,
			m.jenis_indikator,
			m.kinerja,
			m.penduduk,
			m.spasial,
			m.unit_penanggung_jawab,
			m.unit_penyedia_data,
			m.sumber_data,
			m.jangka_waktu_awal,
			m.jangka_waktu_akhir,
			m.periode_pelaporan,
			COALESCE(m.aspek, '') AS aspek
			i.id                                AS indikator_id,
			i.rencana_kinerja_id,
			i.indikator,
			COALESCE(i.tahun, '')               AS indikator_tahun,
			rk.nama_rencana_kinerja,
			COALESCE(rk.tahun, '')              AS rk_tahun,
			COALESCE(rk.kode_opd, '')           AS kode_opd,
			COALESCE(rk.pegawai_id, '')         AS pegawai_id,
			COALESCE(pk.parent, 0)              AS parent_id,
			COALESCE(pkp.nama_pohon, '')        AS parent_nama_pohon,
			COALESCE(t.id, '')                  AS target_id,
			COALESCE(t.target, '')              AS target_value,
			COALESCE(t.satuan, '')              AS target_satuan,
			COALESCE(t.tahun, '')               AS target_tahun
		FROM tb_indikator i
		INNER JOIN tb_manual_ik m ON m.indikator_id = i.id
		INNER JOIN tb_rencana_kinerja rk ON i.rencana_kinerja_id = rk.id
		LEFT JOIN tb_pohon_kinerja pk  ON rk.id_pohon  = pk.id
		LEFT JOIN tb_pohon_kinerja pkp ON pk.parent     = pkp.id
		LEFT JOIN tb_target t          ON t.indikator_id = i.id
		WHERE i.rencana_kinerja_id = ?
		ORDER BY i.id, t.id
	`

	rows, err := tx.QueryContext(ctx, script, rekinId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type manualKey struct {
		manualId    int
		indikatorId string
	}

	order := make([]manualKey, 0)
	resultMap := make(map[manualKey]domain.ManualIK)
	targetSeen := make(map[manualKey]map[string]bool)

	for rows.Next() {
		var (
			manualIK                                               domain.ManualIK
			indikatorId, rencanaKinerjaId, namaIndikator, indTahun string
			namaRekin, rkTahun, kodeOpdRow, pegawaiId              string
			parentId                                               int
			parentNamaPohon                                        string
			targetId, targetValue, targetSatuan, targetTahun       string
		)

		if scanErr := rows.Scan(
			&manualIK.Id,
			&manualIK.IndikatorId,
			&manualIK.Perspektif,
			&manualIK.TujuanRekin,
			&manualIK.Definisi,
			&manualIK.KeyActivities,
			&manualIK.Formula,
			&manualIK.JenisIndikator,
			&manualIK.Kinerja,
			&manualIK.Penduduk,
			&manualIK.Spatial,
			&manualIK.UnitPenanggungJawab,
			&manualIK.UnitPenyediaData,
			&manualIK.SumberData,
			&manualIK.JangkaWaktuAwal,
			&manualIK.JangkaWaktuAkhir,
			&manualIK.PeriodePelaporan,
			&manualIK.Aspek,
			&indikatorId,
			&rencanaKinerjaId,
			&namaIndikator,
			&indTahun,
			&namaRekin,
			&rkTahun,
			&kodeOpdRow,
			&pegawaiId,
			&parentId,
			&parentNamaPohon,
			&targetId,
			&targetValue,
			&targetSatuan,
			&targetTahun,
		); scanErr != nil {
			return nil, scanErr
		}

		key := manualKey{manualId: manualIK.Id, indikatorId: manualIK.IndikatorId}
		existing, exists := resultMap[key]
		if !exists {
			manualIK.DataIndikator = domain.Indikator{
				Id:               indikatorId,
				RencanaKinerjaId: rencanaKinerjaId,
				Indikator:        namaIndikator,
				Tahun:            indTahun,
				RencanaKinerja: domain.RencanaKinerja{
					Id:                 rencanaKinerjaId,
					NamaRencanaKinerja: namaRekin,
					Tahun:              rkTahun,
					KodeOpd:            kodeOpdRow,
					PegawaiId:          pegawaiId,
					PohonKinerjaParent: domain.PohonKinerja{
						Parent:          parentId,
						NamaPohonParent: parentNamaPohon,
					},
				},
			}
			resultMap[key] = manualIK
			order = append(order, key)
			existing = manualIK
			targetSeen[key] = make(map[string]bool)
		}

		if targetId != "" && !targetSeen[key][targetId] {
			targetSeen[key][targetId] = true
			ind := existing.DataIndikator
			ind.Target = append(ind.Target, domain.Target{
				Id:          targetId,
				IndikatorId: indikatorId,
				Target:      targetValue,
				Satuan:      targetSatuan,
				Tahun:       targetTahun,
			})
			existing.DataIndikator = ind
			resultMap[key] = existing
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]domain.ManualIK, 0, len(order))
	for _, k := range order {
		out = append(out, resultMap[k])
	}
	return out, nil
}
