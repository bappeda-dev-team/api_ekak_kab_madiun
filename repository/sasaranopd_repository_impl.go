package repository

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/domain"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type SasaranOpdRepositoryImpl struct {
}

func NewSasaranOpdRepositoryImpl() *SasaranOpdRepositoryImpl {
	return &SasaranOpdRepositoryImpl{}
}

func (repository *SasaranOpdRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx, KodeOpd string, tahunAwal string, tahunAkhir string, jenisPeriode string) ([]domain.SasaranOpd, error) {
	script := `
    SELECT DISTINCT
        pk.id as pokin_id,
        pk.nama_pohon,
        pk.kode_opd,
        pk.jenis_pohon,
        pk.level_pohon,
        pk.tahun as tahun_pohon,
        pp.id as pelaksana_id,
        pp.pegawai_id,
        p.nip as pelaksana_nip,
        p.nama as nama_pegawai,
        so.id as sasaran_id,
        so.nama_sasaran_opd,
        so.tahun_awal,
        so.tahun_akhir,
        so.jenis_periode,
        so.id_tujuan_opd,
        i.id as indikator_id,
        i.indikator,
        i.rumus_perhitungan,
        i.sumber_data,
        t.id as target_id,
        t.tahun as target_tahun,
        t.target,
        t.satuan
    FROM tb_pohon_kinerja pk
    LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
    LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
    LEFT JOIN (
        SELECT * FROM tb_sasaran_opd 
        WHERE tahun_awal = ? 
        AND tahun_akhir = ? 
        AND jenis_periode = ?
    ) so ON pk.id = so.pokin_id
    LEFT JOIN tb_indikator i ON so.id = i.sasaran_opd_id
    LEFT JOIN tb_target t ON i.id = t.indikator_id
    WHERE pk.level_pohon = 4 AND pk.parent = 0
    AND pk.kode_opd = ?
    AND CAST(pk.tahun AS UNSIGNED) BETWEEN CAST(? AS UNSIGNED) AND CAST(? AS UNSIGNED)
    ORDER BY pk.nama_pohon ASC, so.nama_sasaran_opd ASC`

	rows, err := tx.QueryContext(ctx, script,
		tahunAwal, tahunAkhir, jenisPeriode,
		KodeOpd,
		tahunAwal, tahunAkhir,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pokinMap := make(map[int]*domain.SasaranOpd)
	pelaksanaMap := make(map[string]bool)

	for rows.Next() {
		var (
			pokinId, levelPohon                  int
			namaPohon, kodeOpd                   string
			jenisPohon, tahunPohon               string
			pelaksanaId, pegawaiId, pelaksanaNip sql.NullString
			namaPegawai                          sql.NullString
			sasaranId                            sql.NullInt64
			namaSasaranOpd                       sql.NullString
			idTujuanOpd                          sql.NullInt64
			tahunAwalSasaran, tahunAkhirSasaran  sql.NullString
			jenisPeriodeSasaran                  sql.NullString
			indikatorId, indikator               sql.NullString
			rumusPerhitungan, sumberData         sql.NullString
			targetId, targetTahun                sql.NullString
			targetValue, targetSatuan            sql.NullString
		)

		err := rows.Scan(
			&pokinId, &namaPohon, &kodeOpd, &jenisPohon, &levelPohon, &tahunPohon,
			&pelaksanaId, &pegawaiId, &pelaksanaNip, &namaPegawai,
			&sasaranId, &namaSasaranOpd,
			&tahunAwalSasaran, &tahunAkhirSasaran, &jenisPeriodeSasaran,
			&idTujuanOpd,
			&indikatorId, &indikator,
			&rumusPerhitungan, &sumberData,
			&targetId, &targetTahun, &targetValue, &targetSatuan,
		)
		if err != nil {
			return nil, err
		}

		// Proses SasaranOpd
		sasaranOpd, exists := pokinMap[pokinId]
		if !exists {
			sasaranOpd = &domain.SasaranOpd{
				Id:         pokinId,
				IdPohon:    pokinId,
				NamaPohon:  namaPohon,
				KodeOpd:    kodeOpd,
				JenisPohon: jenisPohon,
				LevelPohon: levelPohon,
				TahunPohon: tahunPohon,
				Pelaksana:  make([]domain.PelaksanaPokin, 0),
				SasaranOpd: make([]domain.SasaranOpdDetail, 0),
			}
			pokinMap[pokinId] = sasaranOpd
		}

		// Proses Pelaksana
		if pelaksanaId.Valid && pegawaiId.Valid && pelaksanaNip.Valid && namaPegawai.Valid {
			pelaksanaKey := fmt.Sprintf("%d-%s", pokinId, pelaksanaId.String)
			if !pelaksanaMap[pelaksanaKey] {
				pelaksanaMap[pelaksanaKey] = true
				sasaranOpd.Pelaksana = append(sasaranOpd.Pelaksana, domain.PelaksanaPokin{
					Id:          pelaksanaId.String,
					PegawaiId:   pegawaiId.String,
					Nip:         pelaksanaNip.String,
					NamaPegawai: namaPegawai.String,
				})
			}
		}

		// Proses Sasaran OPD jika ada
		if sasaranId.Valid && namaSasaranOpd.Valid {
			// Cek apakah sasaran OPD sudah ada di slice
			var sasaranExists bool
			var existingSasaran *domain.SasaranOpdDetail

			for i := range sasaranOpd.SasaranOpd {
				if sasaranOpd.SasaranOpd[i].Id == int(sasaranId.Int64) {
					sasaranExists = true
					existingSasaran = &sasaranOpd.SasaranOpd[i]
					break
				}
			}

			if !sasaranExists {
				newSasaran := domain.SasaranOpdDetail{
					Id:             int(sasaranId.Int64),
					IdPohon:        pokinId,
					NamaSasaranOpd: namaSasaranOpd.String,
					TahunAwal:      tahunAwalSasaran.String,
					TahunAkhir:     tahunAkhirSasaran.String,
					JenisPeriode:   jenisPeriodeSasaran.String,
					IdTujuanOpd:    int(idTujuanOpd.Int64),
					Indikator:      make([]domain.Indikator, 0),
				}
				sasaranOpd.SasaranOpd = append(sasaranOpd.SasaranOpd, newSasaran)
				existingSasaran = &sasaranOpd.SasaranOpd[len(sasaranOpd.SasaranOpd)-1]
			}

			// Proses Indikator
			if indikatorId.Valid && indikator.Valid {
				var indikatorExists bool
				for i := range existingSasaran.Indikator {
					if existingSasaran.Indikator[i].Id == indikatorId.String {
						indikatorExists = true
						// Update target jika ada
						if targetId.Valid && targetTahun.Valid && targetValue.Valid {
							for j := range existingSasaran.Indikator[i].Target {
								if existingSasaran.Indikator[i].Target[j].Tahun == targetTahun.String {
									existingSasaran.Indikator[i].Target[j] = domain.Target{
										Id:          targetId.String,
										IndikatorId: indikatorId.String,
										Tahun:       targetTahun.String,
										Target:      targetValue.String,
										Satuan:      targetSatuan.String,
									}
									break
								}
							}
						}
						break
					}
				}

				if !indikatorExists {
					newInd := domain.Indikator{
						Id:               indikatorId.String,
						Indikator:        indikator.String,
						RumusPerhitungan: rumusPerhitungan,
						SumberData:       sumberData,
						Target:           make([]domain.Target, 0),
					}

					// Inisialisasi target kosong untuk semua tahun
					tahunAwalInt, _ := strconv.Atoi(tahunAwalSasaran.String)
					tahunAkhirInt, _ := strconv.Atoi(tahunAkhirSasaran.String)

					for tahun := tahunAwalInt; tahun <= tahunAkhirInt; tahun++ {
						targetObj := domain.Target{
							Id:          "",
							IndikatorId: indikatorId.String,
							Tahun:       strconv.Itoa(tahun),
							Target:      "",
							Satuan:      "",
						}

						// Jika ada data target untuk tahun ini, gunakan data tersebut
						if targetId.Valid && targetTahun.Valid && targetValue.Valid &&
							targetTahun.String == strconv.Itoa(tahun) {
							targetObj = domain.Target{
								Id:          targetId.String,
								IndikatorId: indikatorId.String,
								Tahun:       targetTahun.String,
								Target:      targetValue.String,
								Satuan:      targetSatuan.String,
							}
						}

						newInd.Target = append(newInd.Target, targetObj)
					}

					existingSasaran.Indikator = append(existingSasaran.Indikator, newInd)
				}
			}
		}
	}

	// Konversi ke slice
	var result []domain.SasaranOpd
	for _, sasaranOpd := range pokinMap {
		result = append(result, *sasaranOpd)
	}

	return result, nil
}

func (repository *SasaranOpdRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, id int) (*domain.SasaranOpd, error) {
	script := `
    SELECT DISTINCT
        pk.id as pokin_id,
        pk.nama_pohon,
        pk.kode_opd,
        od.nama_opd,
        pk.jenis_pohon,
        pk.level_pohon,
        pk.tahun as tahun_pohon,
        pp.id as pelaksana_id,
        pp.pegawai_id,
        p.nip as pelaksana_nip,
        p.nama as nama_pegawai,
        so.id as sasaran_id,
        so.nama_sasaran_opd,
        so.tahun_awal,
        so.tahun_akhir,
        so.jenis_periode,
        so.id_tujuan_opd,
        i.id as indikator_id,
        i.indikator,
	i.definisi_operasional,
        i.rumus_perhitungan,
        i.sumber_data,
        t.id as target_id,
        t.tahun as target_tahun,
        t.target,
        t.satuan
    FROM tb_sasaran_opd so
    JOIN tb_pohon_kinerja pk ON so.pokin_id = pk.id
    LEFT JOIN tb_operasional_daerah od ON pk.kode_opd = od.kode_opd
    LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
    LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
    LEFT JOIN tb_indikator_matrix i ON so.id = i.sasaran_opd_id
    LEFT JOIN tb_target t ON i.kode_indikator = t.indikator_id
    WHERE so.id = ?`

	rows, err := tx.QueryContext(ctx, script, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sasaranOpd *domain.SasaranOpd
	pelaksanaMap := make(map[string]bool)
	indikatorMap := make(map[string]*domain.Indikator)

	for rows.Next() {
		var (
			pokinId, levelPohon                         int
			namaPohon, kodeOpd, namaOpd                 string
			jenisPohon, tahunPohon                      string
			pelaksanaId, pegawaiId, pelaksanaNip        sql.NullString
			namaPegawai                                 sql.NullString
			sasaranId                                   sql.NullInt64
			namaSasaranOpd                              sql.NullString
			idTujuanOpd                                 sql.NullInt64
			tahunAwalSasaran, tahunAkhirSasaran         sql.NullString
			jenisPeriodeSasaran                         sql.NullString
			indikatorId, indikator, definisiOperasional sql.NullString
			rumusPerhitungan, sumberData                sql.NullString
			targetId, targetTahun                       sql.NullString
			targetValue, targetSatuan                   sql.NullString
		)

		err := rows.Scan(
			&pokinId, &namaPohon, &kodeOpd, &namaOpd, &jenisPohon, &levelPohon, &tahunPohon,
			&pelaksanaId, &pegawaiId, &pelaksanaNip, &namaPegawai,
			&sasaranId, &namaSasaranOpd,
			&tahunAwalSasaran, &tahunAkhirSasaran, &jenisPeriodeSasaran,
			&idTujuanOpd,
			&indikatorId, &indikator, &definisiOperasional,
			&rumusPerhitungan, &sumberData,
			&targetId, &targetTahun, &targetValue, &targetSatuan,
		)
		if err != nil {
			return nil, err
		}

		// Inisialisasi SasaranOpd jika belum ada
		if sasaranOpd == nil {
			sasaranOpd = &domain.SasaranOpd{
				Id:         pokinId,
				IdPohon:    pokinId,
				NamaPohon:  namaPohon,
				KodeOpd:    kodeOpd,
				NamaOpd:    namaOpd,
				JenisPohon: jenisPohon,
				LevelPohon: levelPohon,
				TahunPohon: tahunPohon,
				Pelaksana:  make([]domain.PelaksanaPokin, 0),
				SasaranOpd: make([]domain.SasaranOpdDetail, 0),
			}

			// Tambahkan SasaranOpdDetail
			sasaranDetail := domain.SasaranOpdDetail{
				Id:             int(sasaranId.Int64),
				IdPohon:        pokinId,
				NamaSasaranOpd: namaSasaranOpd.String,
				TahunAwal:      tahunAwalSasaran.String,
				TahunAkhir:     tahunAkhirSasaran.String,
				JenisPeriode:   jenisPeriodeSasaran.String,
				IdTujuanOpd:    int(idTujuanOpd.Int64),
				Indikator:      make([]domain.Indikator, 0),
			}
			sasaranOpd.SasaranOpd = append(sasaranOpd.SasaranOpd, sasaranDetail)
		}

		// Proses Pelaksana
		if pelaksanaId.Valid && pegawaiId.Valid && pelaksanaNip.Valid && namaPegawai.Valid {
			pelaksanaKey := fmt.Sprintf("%d-%s", pokinId, pelaksanaId.String)
			if !pelaksanaMap[pelaksanaKey] {
				pelaksanaMap[pelaksanaKey] = true
				sasaranOpd.Pelaksana = append(sasaranOpd.Pelaksana, domain.PelaksanaPokin{
					Id:          pelaksanaId.String,
					PegawaiId:   pegawaiId.String,
					Nip:         pelaksanaNip.String,
					NamaPegawai: namaPegawai.String,
				})
			}
		}

		// Proses Indikator
		if indikatorId.Valid && indikator.Valid {
			ind, exists := indikatorMap[indikatorId.String]
			if !exists {
				ind = &domain.Indikator{
					Id:                  indikatorId.String,
					Indikator:           indikator.String,
					DefinisiOperasional: definisiOperasional,
					RumusPerhitungan:    rumusPerhitungan,
					SumberData:          sumberData,
					Target:              make([]domain.Target, 0),
				}

				// Inisialisasi target untuk semua tahun
				tahunAwalInt, _ := strconv.Atoi(tahunAwalSasaran.String)
				tahunAkhirInt, _ := strconv.Atoi(tahunAkhirSasaran.String)

				for tahun := tahunAwalInt; tahun <= tahunAkhirInt; tahun++ {
					tahunStr := strconv.Itoa(tahun)
					ind.Target = append(ind.Target, domain.Target{
						Id:          "",
						IndikatorId: indikatorId.String,
						Tahun:       tahunStr,
						Target:      "",
						Satuan:      "",
					})
				}

				indikatorMap[indikatorId.String] = ind
				sasaranOpd.SasaranOpd[0].Indikator = append(sasaranOpd.SasaranOpd[0].Indikator, *ind)
			}

			// Update target jika ada
			if targetId.Valid && targetTahun.Valid && targetValue.Valid {
				for i := range ind.Target {
					if ind.Target[i].Tahun == targetTahun.String {
						ind.Target[i] = domain.Target{
							Id:          targetId.String,
							IndikatorId: indikatorId.String,
							Tahun:       targetTahun.String,
							Target:      targetValue.String,
							Satuan:      targetSatuan.String,
						}

						// Update target di sasaranOpd
						for j := range sasaranOpd.SasaranOpd[0].Indikator {
							if sasaranOpd.SasaranOpd[0].Indikator[j].Id == indikatorId.String {
								sasaranOpd.SasaranOpd[0].Indikator[j].Target[i] = ind.Target[i]
								break
							}
						}
						break
					}
				}
			}
		}
	}

	if sasaranOpd == nil {
		return nil, errors.New("sasaran opd not found")
	}

	return sasaranOpd, nil
}

func (repository *SasaranOpdRepositoryImpl) Create(ctx context.Context, tx *sql.Tx, sasaranOpd domain.SasaranOpdDetail) error {
	// Insert Sasaran OPD
	scriptSasaran := `INSERT INTO tb_sasaran_opd 
        (id, pokin_id, nama_sasaran_opd, id_tujuan_opd, tahun_awal, tahun_akhir, jenis_periode) 
        VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := tx.ExecContext(ctx, scriptSasaran,
		sasaranOpd.Id,
		sasaranOpd.IdPohon,
		sasaranOpd.NamaSasaranOpd,
		sasaranOpd.IdTujuanOpd,
		sasaranOpd.TahunAwal,
		sasaranOpd.TahunAkhir,
		sasaranOpd.JenisPeriode,
	)
	if err != nil {
		return err
	}

	// Insert Indikator
	for _, indikator := range sasaranOpd.Indikator {
		scriptIndikator := `INSERT INTO tb_indikator_matrix
    (kode_indikator, sasaran_opd_id, indikator, rumus_perhitungan, sumber_data, definisi_operasional, jenis)
    VALUES (?, ?, ?, ?, ?, ?, ?)`
		_, err = tx.ExecContext(ctx, scriptIndikator,
			indikator.KodeIndikator, sasaranOpd.Id,
			indikator.Indikator, indikator.RumusPerhitungan, indikator.SumberData,
			indikator.DefinisiOperasional, indikator.Jenis,
		)
		if err != nil {
			return err
		}

		// Insert Target
		for _, target := range indikator.Target {
			if target.Target != "" {
				scriptTarget := `INSERT INTO tb_target 
                    (id, indikator_id, tahun, target, satuan) 
                    VALUES (?, ?, ?, ?, ?)`

				_, err = tx.ExecContext(ctx, scriptTarget,
					target.Id,
					target.IndikatorId,
					target.Tahun,
					target.Target,
					target.Satuan,
				)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (repository *SasaranOpdRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, sasaranOpd domain.SasaranOpdDetail) (domain.SasaranOpdDetail, error) {
	// 1. Update data pokok sasaran_opd
	scriptSasaran := `
        UPDATE tb_sasaran_opd 
        SET nama_sasaran_opd = ?,
            id_tujuan_opd   = ?,
            tahun_awal      = ?,
            tahun_akhir     = ?,
            jenis_periode   = ?
        WHERE id = ?`
	_, err := tx.ExecContext(ctx, scriptSasaran,
		sasaranOpd.NamaSasaranOpd,
		sasaranOpd.IdTujuanOpd,
		sasaranOpd.TahunAwal,
		sasaranOpd.TahunAkhir,
		sasaranOpd.JenisPeriode,
		sasaranOpd.Id)
	if err != nil {
		return sasaranOpd, err
	}
	// 2. Ambil kode_indikator yang sudah ada di DB untuk sasaran ini
	// existingIndikatorMap := make(map[string]bool)
	// existingTargetMap := make(map[string]map[string]bool) // map[kode_indikator]map[target_id]bool
	// DELETE INDIKATOR LAMA
	scriptDeleteIndikator := "DELETE FROM tb_indikator_matrix WHERE sasaran_opd_id = ?"
	_, err = tx.ExecContext(ctx, scriptDeleteIndikator, sasaranOpd.Id)
	if err != nil {
		return sasaranOpd, err
	}
	// 4. Proses setiap indikator dari request
	for _, indikator := range sasaranOpd.Indikator {
		kode := indikator.KodeIndikator
		// INSERT indikator baru
		_, err := tx.ExecContext(ctx, `
                INSERT INTO tb_indikator_matrix
                    (kode_indikator, sasaran_opd_id, indikator, rumus_perhitungan,
                     sumber_data, definisi_operasional, jenis)
                VALUES (?, ?, ?, ?, ?, ?, 'renstra')`,
			kode,
			sasaranOpd.Id,
			indikator.Indikator,
			indikator.RumusPerhitungan.String,
			indikator.SumberData.String,
			indikator.DefinisiOperasional.String)
		if err != nil {
			return sasaranOpd, err
		}
		// 5. Proses target untuk indikator ini
		for _, target := range indikator.Target {
			// INSERT target baru
			_, err := tx.ExecContext(ctx, `
                    INSERT INTO tb_target (id, indikator_id, tahun, target, satuan)
                    VALUES (?, ?, ?, ?, ?)`,
				target.Id,
				kode,
				target.Tahun,
				target.Target,
				target.Satuan)
			if err != nil {
				return sasaranOpd, err
			}
		}
	}
	return sasaranOpd, nil
}

func (repository *SasaranOpdRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, id string) error {
	// Delete targets first (cascade)
	scriptDeleteTargets := `DELETE t FROM tb_target t 
                           INNER JOIN tb_indikator_matrix i ON t.indikator_id = i.kode_indikator 
                           WHERE i.sasaran_opd_id = ?`
	_, err := tx.ExecContext(ctx, scriptDeleteTargets, id)
	if err != nil {
		return err
	}

	// Delete indikators
	scriptDeleteIndikators := `DELETE FROM tb_indikator_matrix WHERE sasaran_opd_id = ?`
	_, err = tx.ExecContext(ctx, scriptDeleteIndikators, id)
	if err != nil {
		return err
	}

	// Delete sasaran opd
	scriptDeleteSasaran := `DELETE FROM tb_sasaran_opd WHERE id = ?`
	result, err := tx.ExecContext(ctx, scriptDeleteSasaran, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("sasaran opd not found")
	}

	return nil
}

func (repository *SasaranOpdRepositoryImpl) FindByIdSasaran(ctx context.Context, tx *sql.Tx, id int) (*domain.SasaranOpdDetail, error) {
	fmt.Printf("Repository FindByIdSasaran - Query untuk ID: %d\n", id)

	// Query untuk mendapatkan data sasaran OPD
	scriptSasaran := `
    SELECT 
        CAST(so.id AS CHAR) as id, 
        so.pokin_id,
        so.nama_sasaran_opd,
        so.tahun_awal,
        so.tahun_akhir,
        so.jenis_periode
    FROM tb_sasaran_opd so
    WHERE so.id = ?`

	var sasaranOpd domain.SasaranOpdDetail
	err := tx.QueryRowContext(ctx, scriptSasaran, id).Scan(
		&sasaranOpd.Id, // Sekarang akan menerima string
		&sasaranOpd.IdPohon,
		&sasaranOpd.NamaSasaranOpd,
		&sasaranOpd.TahunAwal,
		&sasaranOpd.TahunAkhir,
		&sasaranOpd.JenisPeriode,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("sasaran opd not found")
		}
		return nil, fmt.Errorf("error scanning sasaran opd: %v", err)
	}

	// Query untuk mendapatkan indikator dan target
	scriptIndikatorTarget := `
    SELECT 
        i.id,
        i.indikator,
        i.rumus_perhitungan,
        i.sumber_data,
        t.id,
        t.tahun,
        t.target,
        t.satuan
    FROM tb_indikator i
    LEFT JOIN tb_target t ON i.id = t.indikator_id
    WHERE i.sasaran_opd_id = ?`

	rows, err := tx.QueryContext(ctx, scriptIndikatorTarget, id)
	if err != nil {
		return nil, fmt.Errorf("error querying indikator: %v", err)
	}
	defer rows.Close()

	indikatorMap := make(map[string]*domain.Indikator)

	for rows.Next() {
		var (
			indikatorId, indikator          string
			rumusPerhitungan, sumberData    sql.NullString
			targetId, tahun, target, satuan sql.NullString
		)

		err := rows.Scan(
			&indikatorId,
			&indikator,
			&rumusPerhitungan,
			&sumberData,
			&targetId,
			&tahun,
			&target,
			&satuan,
		)
		if err != nil {
			return nil, err
		}

		// Cek apakah indikator sudah ada di map
		ind, exists := indikatorMap[indikatorId]
		if !exists {
			ind = &domain.Indikator{
				Id:               indikatorId,
				Indikator:        indikator,
				RumusPerhitungan: rumusPerhitungan,
				SumberData:       sumberData,
				Target:           make([]domain.Target, 0),
			}
			indikatorMap[indikatorId] = ind
		}

		// Tambahkan target jika ada
		if targetId.Valid && tahun.Valid {
			target := domain.Target{
				Id:          targetId.String,
				IndikatorId: indikatorId,
				Tahun:       tahun.String,
				Target:      target.String,
				Satuan:      satuan.String,
			}
			ind.Target = append(ind.Target, target)
		}
	}

	// Convert map ke slice
	sasaranOpd.Indikator = make([]domain.Indikator, 0, len(indikatorMap))
	for _, ind := range indikatorMap {
		sasaranOpd.Indikator = append(sasaranOpd.Indikator, *ind)
	}

	return &sasaranOpd, nil
}

// ini sudah bisa kurang
func (repository *SasaranOpdRepositoryImpl) FindByIdPokin(ctx context.Context, tx *sql.Tx, idPokin int, tahun string) (*domain.SasaranOpd, error) {
	// Query dimodifikasi untuk validasi dengan tb_periode dan mengambil data dari tb_indikator
	query := `
    WITH target_data AS (
        SELECT 
            id,
            indikator_id,
            tahun,
            target,
            satuan
        FROM tb_target 
        WHERE tahun = ?
    )
    SELECT DISTINCT
        pk.id as pokin_id,
        pk.nama_pohon,
        pk.jenis_pohon,
        pk.level_pohon,
        pk.tahun as tahun_pohon,
        pp.id as pelaksana_id,
        pp.pegawai_id,
        p.nip as pelaksana_nip,
        p.nama as nama_pegawai,
        so.id as sasaran_id,
        so.nama_sasaran_opd,
        so.tahun_awal,
        so.tahun_akhir,
        so.jenis_periode,
        i.id as indikator_id,
        i.indikator,
        i.rumus_perhitungan,
        i.sumber_data,
        t.id as target_id,
        t.tahun as target_tahun,
        t.target,
        t.satuan
    FROM tb_pohon_kinerja pk
    LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
    LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
    LEFT JOIN tb_sasaran_opd so ON pk.id = so.pokin_id
    INNER JOIN tb_periode per ON (so.tahun_awal = per.tahun_awal AND so.tahun_akhir = per.tahun_akhir)
    LEFT JOIN tb_indikator i ON so.id = i.sasaran_opd_id
    LEFT JOIN target_data t ON i.id = t.indikator_id
    WHERE pk.id = ?
    ORDER BY so.nama_sasaran_opd ASC, i.id ASC`

	rows, err := tx.QueryContext(ctx, query, tahun, idPokin)
	if err != nil {
		return nil, fmt.Errorf("error executing query: %v", err)
	}
	defer rows.Close()

	sasaranOpd := &domain.SasaranOpd{}
	pelaksanaMap := make(map[string]bool)
	sasaranMap := make(map[int]*domain.SasaranOpdDetail)
	indikatorMap := make(map[string]*domain.Indikator)
	firstRow := true

	for rows.Next() {
		var (
			pokinId                                           int
			namaPohon, jenisPohon                             string
			levelPohon                                        int
			tahunPohon                                        string
			pelaksanaId, pegawaiId, pelaksanaNip, namaPegawai sql.NullString
			sasaranId                                         sql.NullInt64
			namaSasaran, tahunAwal, tahunAkhir, jenisPeriode  sql.NullString
			indikatorId, indikatorNama                        sql.NullString
			rumusPerhitungan, sumberData                      sql.NullString
			targetId, targetTahun, targetValue, targetSatuan  sql.NullString
		)

		if err := rows.Scan(
			&pokinId, &namaPohon, &jenisPohon, &levelPohon, &tahunPohon,
			&pelaksanaId, &pegawaiId, &pelaksanaNip, &namaPegawai,
			&sasaranId, &namaSasaran, &tahunAwal, &tahunAkhir, &jenisPeriode,
			&indikatorId, &indikatorNama, &rumusPerhitungan, &sumberData,
			&targetId, &targetTahun, &targetValue, &targetSatuan,
		); err != nil {
			return nil, fmt.Errorf("error scanning row: %v", err)
		}

		// Set pohon kinerja info pada baris pertama
		if firstRow {
			sasaranOpd.IdPohon = pokinId
			sasaranOpd.NamaPohon = namaPohon
			sasaranOpd.JenisPohon = jenisPohon
			sasaranOpd.LevelPohon = levelPohon
			sasaranOpd.TahunPohon = tahunPohon
			firstRow = false
		}

		// Process Pelaksana
		if pelaksanaId.Valid && !pelaksanaMap[pelaksanaId.String] {
			pelaksanaMap[pelaksanaId.String] = true
			sasaranOpd.Pelaksana = append(sasaranOpd.Pelaksana, domain.PelaksanaPokin{
				Id:          pelaksanaId.String,
				PegawaiId:   pegawaiId.String,
				Nip:         pelaksanaNip.String,
				NamaPegawai: namaPegawai.String,
			})
		}

		// Process Sasaran OPD
		if sasaranId.Valid {
			sasaranIdInt := int(sasaranId.Int64)
			sasaran, exists := sasaranMap[sasaranIdInt]
			if !exists {
				sasaran = &domain.SasaranOpdDetail{
					Id:             sasaranIdInt,
					IdPohon:        pokinId,
					NamaSasaranOpd: namaSasaran.String,
					TahunAwal:      tahunAwal.String,
					TahunAkhir:     tahunAkhir.String,
					JenisPeriode:   jenisPeriode.String,
					Indikator:      make([]domain.Indikator, 0),
				}
				sasaranMap[sasaranIdInt] = sasaran
			}

			// Process Indikator
			if indikatorId.Valid {
				indikator, exists := indikatorMap[indikatorId.String]
				if !exists {
					// Buat indikator baru
					indikator = &domain.Indikator{
						Id:               indikatorId.String,
						SasaranOpdId:     sasaranIdInt,
						Indikator:        indikatorNama.String,
						RumusPerhitungan: rumusPerhitungan,
						SumberData:       sumberData,
						Target:           make([]domain.Target, 0),
					}

					// Add empty target by default
					target := domain.Target{
						Id:          "",
						IndikatorId: indikatorId.String,
						Tahun:       tahun,
						Target:      "",
						Satuan:      "",
					}

					// Update target if exists
					if targetId.Valid {
						target.Id = targetId.String
						target.Target = targetValue.String
						target.Satuan = targetSatuan.String
					}

					indikator.Target = append(indikator.Target, target)
					indikatorMap[indikatorId.String] = indikator
					sasaran.Indikator = append(sasaran.Indikator, *indikator)
				} else {
					// Jika indikator sudah ada, update target jika diperlukan
					if targetId.Valid {
						target := domain.Target{
							Id:          targetId.String,
							IndikatorId: indikatorId.String,
							Tahun:       targetTahun.String,
							Target:      targetValue.String,
							Satuan:      targetSatuan.String,
						}
						indikator.Target = append(indikator.Target, target)
					}
				}
			}
		}
	}

	// Convert maps to slices and sort by nama_sasaran_opd
	var sasaranOpdSlice []domain.SasaranOpdDetail
	for _, sasaran := range sasaranMap {
		sasaranOpdSlice = append(sasaranOpdSlice, *sasaran)
	}

	// Urutkan slice berdasarkan nama_sasaran_opd
	sort.Slice(sasaranOpdSlice, func(i, j int) bool {
		return sasaranOpdSlice[i].NamaSasaranOpd < sasaranOpdSlice[j].NamaSasaranOpd
	})

	sasaranOpd.SasaranOpd = sasaranOpdSlice

	return sasaranOpd, nil
}

// sek iki lali opo
func (repository *SasaranOpdRepositoryImpl) FindIdPokinSasaran(ctx context.Context, tx *sql.Tx, id int) (domain.PohonKinerja, error) {
	scriptPokin := `
    SELECT DISTINCT
        pk.id, 
        pk.parent, 
        pk.nama_pohon, 
        pk.jenis_pohon, 
        pk.level_pohon, 
        pk.kode_opd, 
        pk.keterangan, 
        pk.tahun,
        pk.status,
        i.id as indikator_id,
        i.indikator as nama_indikator,
        t.id as target_id,
        t.target,
        t.satuan,
        t.tahun as tahun_target
    FROM 
        tb_pohon_kinerja pk 
        LEFT JOIN tb_indikator i ON pk.id = i.pokin_id
        LEFT JOIN tb_target t ON i.id = t.indikator_id
    WHERE 
        pk.id = ?
    ORDER BY t.id DESC
    LIMIT 1`

	rows, err := tx.QueryContext(ctx, scriptPokin, id)
	if err != nil {
		return domain.PohonKinerja{}, fmt.Errorf("error querying pohon kinerja: %v", err)
	}
	defer rows.Close()

	var pohonKinerja domain.PohonKinerja
	indikatorMap := make(map[string]*domain.Indikator)
	dataFound := false

	for rows.Next() {
		var (
			indikatorId, namaIndikator            sql.NullString
			targetId, target, satuan, tahunTarget sql.NullString
		)

		err := rows.Scan(
			&pohonKinerja.Id,
			&pohonKinerja.Parent,
			&pohonKinerja.NamaPohon,
			&pohonKinerja.JenisPohon,
			&pohonKinerja.LevelPohon,
			&pohonKinerja.KodeOpd,
			&pohonKinerja.Keterangan,
			&pohonKinerja.Tahun,
			&pohonKinerja.Status,
			&indikatorId,
			&namaIndikator,
			&targetId,
			&target,
			&satuan,
			&tahunTarget,
		)
		if err != nil {
			return domain.PohonKinerja{}, fmt.Errorf("error scanning row: %v", err)
		}

		dataFound = true

		if indikatorId.Valid && namaIndikator.Valid {
			ind := &domain.Indikator{
				Id:        indikatorId.String,
				Indikator: namaIndikator.String,
				PokinId:   fmt.Sprint(pohonKinerja.Id),
				Target:    []domain.Target{},
			}

			if targetId.Valid && target.Valid && satuan.Valid {
				targetObj := domain.Target{
					Id:          targetId.String,
					IndikatorId: indikatorId.String,
					Target:      target.String,
					Satuan:      satuan.String,
					Tahun:       tahunTarget.String,
				}
				ind.Target = append(ind.Target, targetObj)
			}

			indikatorMap[indikatorId.String] = ind
			pohonKinerja.Indikator = append(pohonKinerja.Indikator, *ind)
		}
	}

	if !dataFound {
		return domain.PohonKinerja{}, fmt.Errorf("pohon kinerja with id %d not found", id)
	}

	return pohonKinerja, nil
}

func (repository *SasaranOpdRepositoryImpl) FindByTahun(ctx context.Context, tx *sql.Tx, kodeOpd string, tahun string, jenisPeriode string) ([]domain.SasaranOpd, error) {
	script := `
    WITH RECURSIVE hierarchy AS (
        SELECT DISTINCT
            pk.id as pokin_id,
            pk.nama_pohon,
            pk.kode_opd,
            pk.jenis_pohon,
            pk.level_pohon,
            pk.tahun as tahun_pohon,
            pp.id as pelaksana_id,
            pp.pegawai_id,
            p.nip as pelaksana_nip,
            p.nama as nama_pegawai,
            so.id as sasaran_id,
            so.nama_sasaran_opd,
            so.tahun_awal,
            so.tahun_akhir,
            so.jenis_periode,
            so.id_tujuan_opd,
            i.id as indikator_id,
            i.indikator,
            i.rumus_perhitungan,
            i.sumber_data,
            t.id as target_id,
            t.tahun as target_tahun,
            t.target,
            t.satuan
        FROM tb_pohon_kinerja pk
        LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
        LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
        INNER JOIN tb_sasaran_opd so ON pk.id = so.pokin_id  -- Ubah LEFT JOIN jadi INNER JOIN
        LEFT JOIN tb_indikator i ON so.id = i.sasaran_opd_id
        LEFT JOIN tb_target t ON i.id = t.indikator_id AND t.tahun = ?
        WHERE pk.level_pohon = 4 
        AND pk.parent = 0
        AND pk.kode_opd = ?
        AND CAST(pk.tahun AS SIGNED) >= CAST(so.tahun_awal AS SIGNED)  -- Tahun pokin harus >= tahun awal sasaran
        AND CAST(pk.tahun AS SIGNED) <= CAST(so.tahun_akhir AS SIGNED)  -- Tahun pokin harus <= tahun akhir sasaran
        AND CAST(? AS SIGNED) BETWEEN CAST(so.tahun_awal AS SIGNED) AND CAST(so.tahun_akhir AS SIGNED)
        AND so.jenis_periode = ?
    )
    SELECT * FROM hierarchy
    ORDER BY 
        nama_pohon ASC,
        nama_sasaran_opd ASC
    `

	rows, err := tx.QueryContext(ctx, script,
		tahun, // untuk filter target
		kodeOpd,
		tahun, // untuk cek range sasaran
		jenisPeriode,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pokinMap := make(map[int]*domain.SasaranOpd)
	pelaksanaMap := make(map[string]bool)

	for rows.Next() {
		var (
			pokinId, levelPohon                        int
			namaPohon, kodeOpd, jenisPohon, tahunPohon string
			pelaksanaId, pegawaiId, pelaksanaNip       sql.NullString
			namaPegawai                                sql.NullString
			sasaranId                                  sql.NullInt64
			namaSasaranOpd                             sql.NullString
			idTujuanOpd                                sql.NullInt64
			tahunAwalSasaran, tahunAkhirSasaran        sql.NullString
			jenisPeriodeSasaran                        sql.NullString
			indikatorId, indikator                     sql.NullString
			rumusPerhitungan, sumberData               sql.NullString
			targetId, targetTahun                      sql.NullString
			targetValue, targetSatuan                  sql.NullString
		)

		err := rows.Scan(
			&pokinId, &namaPohon, &kodeOpd, &jenisPohon, &levelPohon, &tahunPohon,
			&pelaksanaId, &pegawaiId, &pelaksanaNip, &namaPegawai,
			&sasaranId, &namaSasaranOpd,
			&tahunAwalSasaran, &tahunAkhirSasaran, &jenisPeriodeSasaran,
			&idTujuanOpd,
			&indikatorId, &indikator,
			&rumusPerhitungan, &sumberData,
			&targetId, &targetTahun, &targetValue, &targetSatuan,
		)
		if err != nil {
			return nil, err
		}

		// Proses Pohon Kinerja
		sasaranOpd, exists := pokinMap[pokinId]
		if !exists {
			sasaranOpd = &domain.SasaranOpd{
				Id:         pokinId,
				IdPohon:    pokinId,
				KodeOpd:    kodeOpd,
				NamaPohon:  namaPohon,
				JenisPohon: jenisPohon,
				LevelPohon: levelPohon,
				TahunPohon: tahunPohon,
				Pelaksana:  make([]domain.PelaksanaPokin, 0),
				SasaranOpd: make([]domain.SasaranOpdDetail, 0),
			}
			pokinMap[pokinId] = sasaranOpd
		}

		// Proses Pelaksana
		if pelaksanaId.Valid && !pelaksanaMap[pelaksanaId.String] {
			pelaksanaMap[pelaksanaId.String] = true
			sasaranOpd.Pelaksana = append(sasaranOpd.Pelaksana, domain.PelaksanaPokin{
				Id:          pelaksanaId.String,
				PegawaiId:   pegawaiId.String,
				Nip:         pelaksanaNip.String,
				NamaPegawai: namaPegawai.String,
			})
		}

		// Proses Sasaran
		if sasaranId.Valid {
			var sasaranExists bool
			var existingSasaran *domain.SasaranOpdDetail

			for i := range sasaranOpd.SasaranOpd {
				if sasaranOpd.SasaranOpd[i].Id == int(sasaranId.Int64) {
					sasaranExists = true
					existingSasaran = &sasaranOpd.SasaranOpd[i]
					break
				}
			}

			if !sasaranExists {
				newSasaran := domain.SasaranOpdDetail{
					Id:             int(sasaranId.Int64),
					IdPohon:        pokinId,
					NamaSasaranOpd: namaSasaranOpd.String,
					IdTujuanOpd:    int(idTujuanOpd.Int64),
					TahunAwal:      tahunAwalSasaran.String,
					TahunAkhir:     tahunAkhirSasaran.String,
					JenisPeriode:   jenisPeriodeSasaran.String,
					Indikator:      make([]domain.Indikator, 0),
				}
				sasaranOpd.SasaranOpd = append(sasaranOpd.SasaranOpd, newSasaran)
				existingSasaran = &sasaranOpd.SasaranOpd[len(sasaranOpd.SasaranOpd)-1]
			}

			// Proses Indikator
			if indikatorId.Valid {
				var indikatorExists bool
				var existingIndikator *domain.Indikator

				for i := range existingSasaran.Indikator {
					if existingSasaran.Indikator[i].Id == indikatorId.String {
						indikatorExists = true
						existingIndikator = &existingSasaran.Indikator[i]
						break
					}
				}

				if !indikatorExists {
					newIndikator := domain.Indikator{
						Id:               indikatorId.String,
						Indikator:        indikator.String,
						RumusPerhitungan: rumusPerhitungan,
						SumberData:       sumberData,
						Target:           make([]domain.Target, 0),
					}
					existingSasaran.Indikator = append(existingSasaran.Indikator, newIndikator)
					existingIndikator = &existingSasaran.Indikator[len(existingSasaran.Indikator)-1]
				}

				// Proses Target
				if targetId.Valid && targetTahun.Valid {
					target := domain.Target{
						Id:          targetId.String,
						IndikatorId: indikatorId.String,
						Tahun:       targetTahun.String,
						Target:      targetValue.String,
						Satuan:      targetSatuan.String,
					}
					existingIndikator.Target = append(existingIndikator.Target, target)
				}
			}
		}
	}

	var result []domain.SasaranOpd
	for _, sasaranOpd := range pokinMap {
		result = append(result, *sasaranOpd)
	}

	return result, nil
}

func (repository *SasaranOpdRepositoryImpl) FindByNipAndOpd(
	ctx context.Context, tx *sql.Tx,
	nip, kodeOpd, tahun string,
) ([]domain.SasaranOpd, error) {
	script := `
    SELECT DISTINCT
        pk.id            AS pokin_id,
        pk.nama_pohon,
        pk.kode_opd,
        pk.jenis_pohon,
        pk.level_pohon,
        pk.tahun         AS tahun_pohon,
        pp.id            AS pelaksana_id,
        pp.pegawai_id,
        p.nip            AS pelaksana_nip,
        p.nama           AS nama_pegawai,
        so.id            AS sasaran_id,
        so.nama_sasaran_opd,
        so.tahun_awal,
        so.tahun_akhir,
        so.jenis_periode,
        so.id_tujuan_opd,
        im.id                   AS indikator_id,
        im.kode_indikator,
        im.indikator,
        im.rumus_perhitungan,
        im.sumber_data,
        im.definisi_operasional,
        im.jenis                AS indikator_jenis,
        t.id             AS target_id,
        t.tahun          AS target_tahun,
        t.target,
        t.satuan
    FROM tb_pohon_kinerja pk
    LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
    LEFT JOIN tb_pegawai p          ON pp.pegawai_id = p.id
    INNER JOIN tb_sasaran_opd so    ON pk.id = so.pokin_id
    INNER JOIN tb_periode per
        ON  per.tahun_awal    = so.tahun_awal
        AND per.tahun_akhir   = so.tahun_akhir
        AND per.jenis_periode = so.jenis_periode
    LEFT JOIN tb_indikator_matrix im ON so.id = im.sasaran_opd_id AND im.jenis = 'renstra'
    LEFT JOIN tb_target t ON im.kode_indikator = t.indikator_id AND t.tahun = ? AND t.jenis = 'penetapan'
    WHERE pk.level_pohon = 4
      AND pk.parent = 0
      AND pk.kode_opd = ?
      AND pk.tahun = ?
      AND EXISTS (
          SELECT 1 FROM tb_pelaksana_pokin pp2
          INNER JOIN tb_pegawai p2 ON pp2.pegawai_id = p2.id
          WHERE pp2.pohon_kinerja_id = pk.id AND p2.nip = ?
      )
      AND CAST(? AS SIGNED) BETWEEN CAST(so.tahun_awal AS SIGNED) AND CAST(so.tahun_akhir AS SIGNED)
    ORDER BY pk.nama_pohon ASC, so.nama_sasaran_opd ASC`
	// INDIKATOR DARI RENSTRA
	// TARGET DARI PENETAPAN

	rows, err := tx.QueryContext(ctx, script, tahun, kodeOpd, tahun, nip, tahun)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pokinMap := make(map[int]*domain.SasaranOpd)
	pelaksanaSet := make(map[string]bool)
	sasaranMap := make(map[string]*domain.SasaranOpdDetail) // "pokinId-sasaranId"
	indikatorMap := make(map[string]*domain.Indikator)      // "sasKey-indikatorId"
	targetSet := make(map[string]bool)                      // "indKey-targetId"

	for rows.Next() {
		var (
			pokinId, levelPohon                           int
			namaPohon, kodeOpdRow, jenisPohon, tahunPohon string
			pelaksanaId, pegawaiId, pelaksanaNip          sql.NullString
			namaPegawai                                   sql.NullString
			sasaranId                                     sql.NullInt64
			namaSasaranOpd                                sql.NullString
			idTujuanOpd                                   sql.NullInt64
			tahunAwalSasaran, tahunAkhirSasaran           sql.NullString
			jenisPeriodeSasaran                           sql.NullString
			kodeIndikator                                 sql.NullString
			indikatorNama                                 sql.NullString
			definisiOperasional, indikatorJenis           sql.NullString
			indikatorId                                   sql.NullString
			rumusPerhitungan, sumberData                  sql.NullString
			targetId, targetTahun                         sql.NullString
			targetValue, targetSatuan                     sql.NullString
		)
		if err := rows.Scan(
			&pokinId, &namaPohon, &kodeOpdRow, &jenisPohon, &levelPohon, &tahunPohon,
			&pelaksanaId, &pegawaiId, &pelaksanaNip, &namaPegawai,
			&sasaranId, &namaSasaranOpd,
			&tahunAwalSasaran, &tahunAkhirSasaran, &jenisPeriodeSasaran,
			&idTujuanOpd,
			&indikatorId, &kodeIndikator, &indikatorNama,
			&rumusPerhitungan, &sumberData, &definisiOperasional, &indikatorJenis,
			&targetId, &targetTahun, &targetValue, &targetSatuan,
		); err != nil {
			return nil, err
		}

		// ── Pokin ──────────────────────────────────────────────
		if _, exists := pokinMap[pokinId]; !exists {
			pokinMap[pokinId] = &domain.SasaranOpd{
				Id: pokinId, IdPohon: pokinId,
				KodeOpd:    kodeOpdRow,
				NamaPohon:  namaPohon,
				JenisPohon: jenisPohon,
				LevelPohon: levelPohon,
				TahunPohon: tahunPohon,
				Pelaksana:  make([]domain.PelaksanaPokin, 0),
				SasaranOpd: make([]domain.SasaranOpdDetail, 0),
			}
		}
		so := pokinMap[pokinId]

		// ── Pelaksana (dedup by pelaksana id) ──────────────────
		if pelaksanaId.Valid {
			plKey := fmt.Sprintf("%d-%s", pokinId, pelaksanaId.String)
			if !pelaksanaSet[plKey] {
				pelaksanaSet[plKey] = true
				so.Pelaksana = append(so.Pelaksana, domain.PelaksanaPokin{
					Id: pelaksanaId.String, PegawaiId: pegawaiId.String,
					Nip: pelaksanaNip.String, NamaPegawai: namaPegawai.String,
				})
			}
		}

		if !sasaranId.Valid {
			continue
		}

		// ── Sasaran (O(1) via map) ─────────────────────────────
		sasKey := fmt.Sprintf("%d-%d", pokinId, sasaranId.Int64)
		if _, exists := sasaranMap[sasKey]; !exists {
			so.SasaranOpd = append(so.SasaranOpd, domain.SasaranOpdDetail{
				Id:             int(sasaranId.Int64),
				IdPohon:        pokinId,
				NamaSasaranOpd: namaSasaranOpd.String,
				IdTujuanOpd:    int(idTujuanOpd.Int64),
				TahunAwal:      tahunAwalSasaran.String,
				TahunAkhir:     tahunAkhirSasaran.String,
				JenisPeriode:   jenisPeriodeSasaran.String,
				Indikator:      make([]domain.Indikator, 0),
			})
			sasaranMap[sasKey] = &so.SasaranOpd[len(so.SasaranOpd)-1]
		}
		sasPtr := sasaranMap[sasKey]

		if !indikatorId.Valid {
			continue
		}

		// ── Indikator (O(1) via map) ───────────────────────────
		indKey := fmt.Sprintf("%s-%s", sasKey, indikatorId.String)
		if _, exists := indikatorMap[indKey]; !exists {
			sasPtr.Indikator = append(sasPtr.Indikator, domain.Indikator{
				Id:                  indikatorId.String,
				KodeIndikator:       kodeIndikator.String,
				Indikator:           indikatorNama.String,
				RumusPerhitungan:    rumusPerhitungan,
				SumberData:          sumberData,
				DefinisiOperasional: definisiOperasional,
				Jenis:               indikatorJenis.String,
				Target:              make([]domain.Target, 0),
			})
			indikatorMap[indKey] = &sasPtr.Indikator[len(sasPtr.Indikator)-1]
		}
		indPtr := indikatorMap[indKey]

		// ── Target (dedup by target id) ────────────────────────
		if targetId.Valid && targetTahun.Valid {
			tgtKey := fmt.Sprintf("%s-%s", indKey, targetId.String)
			if !targetSet[tgtKey] {
				targetSet[tgtKey] = true
				indPtr.Target = append(indPtr.Target, domain.Target{
					Id:          targetId.String,
					IndikatorId: kodeIndikator.String,
					Tahun:       targetTahun.String,
					Target:      targetValue.String,
					Satuan:      targetSatuan.String,
				})
			}
		}
	}

	var result []domain.SasaranOpd
	for _, v := range pokinMap {
		result = append(result, *v)
	}
	return result, nil
}

func (r *SasaranOpdRepositoryImpl) FindSasaranByPeriod(
	ctx context.Context, tx *sql.Tx,
	kodeOpd, tahunAwal, tahunAkhir, jenisPeriode, jenisIndikator string,
) ([]domain.SasaranOpd, error) {
	jenisClause := ""
	var args []interface{}
	// 1. Subquery sasaran (parameter pertama dalam FROM)
	args = append(args, tahunAwal, tahunAkhir, jenisPeriode)
	// 2. jenisClause opsional
	if jenisIndikator != "" {
		jenisClause = "AND im.jenis = ?"
		args = append(args, jenisIndikator)
	}
	// 3. BETWEEN tg.tahun
	args = append(args, tahunAwal, tahunAkhir)
	// 4. WHERE pk luar
	args = append(args, kodeOpd, tahunAwal, tahunAkhir)
	query := fmt.Sprintf(`
        SELECT
            pk.id                                           AS pokin_id,
            pk.nama_pohon,
            pk.kode_opd,
            pk.jenis_pohon,
            pk.level_pohon,
            pk.tahun                                        AS tahun_pohon,
            pp.id                                           AS pelaksana_id,
            pp.pegawai_id,
            p.nip                                           AS pelaksana_nip,
            p.nama                                          AS nama_pegawai,
            so.id                                           AS sasaran_id,
            so.nama_sasaran_opd,
            so.tahun_awal,
            so.tahun_akhir,
            so.jenis_periode,
            so.id_tujuan_opd,
            im.id                                           AS indikator_id,
            im.kode_indikator,
            COALESCE(im.indikator, '')                      AS indikator,
            COALESCE(im.rumus_perhitungan, '')              AS rumus_perhitungan,
            COALESCE(im.sumber_data, '')                    AS sumber_data,
            COALESCE(im.definisi_operasional, '')           AS definisi_operasional,
            COALESCE(im.jenis, '')                          AS indikator_jenis,
            tg.id                                           AS target_id,
            tg.target                                       AS target_value,
            tg.satuan,
            tg.tahun                                        AS tahun_target
        FROM tb_pohon_kinerja pk
        LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
        LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
        LEFT JOIN (
            SELECT * FROM tb_sasaran_opd
            WHERE tahun_awal = ? AND tahun_akhir = ? AND jenis_periode = ?
        ) so ON pk.id = so.pokin_id
        LEFT JOIN tb_indikator_matrix im
            ON so.id = im.sasaran_opd_id %s
        LEFT JOIN tb_target tg
            ON im.kode_indikator = tg.indikator_id
            AND CAST(tg.tahun AS SIGNED) BETWEEN CAST(? AS SIGNED) AND CAST(? AS SIGNED)
        WHERE pk.level_pohon = 4
          AND pk.parent = 0
          AND pk.kode_opd = ?
          AND CAST(pk.tahun AS UNSIGNED) BETWEEN CAST(? AS UNSIGNED) AND CAST(? AS UNSIGNED)
        ORDER BY
            (CASE WHEN so.id IS NULL THEN 1 ELSE 0 END) ASC,
            pk.nama_pohon ASC,
            so.nama_sasaran_opd ASC,
            im.id ASC,
            tg.tahun ASC
    `, jenisClause)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanSasaranRowsOptimized(rows, tahunAwal, tahunAkhir, true)
}

func (r *SasaranOpdRepositoryImpl) FindSasaranByTahun(
	ctx context.Context, tx *sql.Tx,
	kodeOpd, tahun, jenisPeriode, jenisIndikator string,
) ([]domain.SasaranOpd, error) {
	jenisClause := ""
	var args []any
	// 1. Subquery indikator+target: INNER JOIN agar indikator hanya muncul jika punya target di tahun tsb
	args = append(args, tahun) // tg.tahun = ?
	if jenisIndikator != "" {
		jenisClause = "AND im.jenis = ?"
		args = append(args, jenisIndikator)
	}
	// 2. WHERE luar
	args = append(args, kodeOpd, jenisPeriode, tahun, tahun)
	query := fmt.Sprintf(`
        SELECT
            pk.id, pk.nama_pohon, pk.kode_opd, pk.jenis_pohon, pk.level_pohon, pk.tahun,
            pp.id, pp.pegawai_id, p.nip, p.nama,
            so.id, so.nama_sasaran_opd, so.tahun_awal, so.tahun_akhir, so.jenis_periode, so.id_tujuan_opd,
            im_tg.indikator_id,
            im_tg.kode_indikator,
            im_tg.indikator,
            im_tg.rumus_perhitungan,
            im_tg.sumber_data,
            im_tg.definisi_operasional,
            im_tg.indikator_jenis,
            im_tg.target_id,
            im_tg.target_value,
            im_tg.satuan,
            im_tg.tahun_target
        FROM tb_sasaran_opd so
        JOIN  tb_pohon_kinerja pk ON so.pokin_id = pk.id
        LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
        LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
        LEFT JOIN (
            SELECT
                im.id                                   AS indikator_id,
                im.kode_indikator,
                im.sasaran_opd_id,
                COALESCE(im.indikator, '')              AS indikator,
                COALESCE(im.rumus_perhitungan, '')      AS rumus_perhitungan,
                COALESCE(im.sumber_data, '')            AS sumber_data,
                COALESCE(im.definisi_operasional, '')   AS definisi_operasional,
                COALESCE(im.jenis, '')                  AS indikator_jenis,
                tg.id                                   AS target_id,
                tg.target                               AS target_value,
                tg.satuan,
                tg.tahun                                AS tahun_target
            FROM tb_indikator_matrix im
            INNER JOIN tb_target tg
                ON im.kode_indikator = tg.indikator_id
                AND tg.tahun = ?
            %s
        ) im_tg ON so.id = im_tg.sasaran_opd_id
        WHERE pk.kode_opd      = ?
          AND so.jenis_periode = ?
          AND CAST(so.tahun_awal  AS SIGNED) <= CAST(? AS SIGNED)
          AND CAST(so.tahun_akhir AS SIGNED) >= CAST(? AS SIGNED)
        ORDER BY pk.nama_pohon ASC, so.nama_sasaran_opd ASC, im_tg.indikator_id ASC
    `, jenisClause)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanSasaranRowsOptimized(rows, tahun, tahun, false)
}
func (r *SasaranOpdRepositoryImpl) scanSasaranRowsOptimized(
	rows *sql.Rows, tahunAwal, tahunAkhir string, generateFullSlot bool,
) ([]domain.SasaranOpd, error) {
	pokinMap := make(map[int]*domain.SasaranOpd)
	pokinOrder := []int{}
	pelaksanaSet := make(map[string]bool)
	// Map untuk O(1) lookup — hindari linear search
	sasaranMap := make(map[string]*domain.SasaranOpdDetail) // "pokinId-sasaranId"
	indikatorMap := make(map[string]*domain.Indikator)      // "pokinId-sasaranId-indikatorId"
	for rows.Next() {
		var (
			pokinId, levelPohon                        int
			namaPohon, kodeOpd, jenisPohon, tahunPohon string
			pelaksanaId, pegawaiId, pelaksanaNip       sql.NullString
			namaPegawai                                sql.NullString
			sasaranId                                  sql.NullInt64
			namaSasaranOpd                             sql.NullString
			tahunAwalSasaran, tahunAkhirSasaran        sql.NullString
			jenisPeriodeSasaran                        sql.NullString
			idTujuanOpd                                sql.NullInt64
			indikatorId, kodeIndikator                 sql.NullString
			indikatorNama                              sql.NullString
			rumusPerhitungan, sumberData               sql.NullString
			definisiOperasional, indikatorJenis        sql.NullString
			targetId, targetValue, satuan              sql.NullString
			tahunTarget                                sql.NullString
		)
		if err := rows.Scan(
			&pokinId, &namaPohon, &kodeOpd, &jenisPohon, &levelPohon, &tahunPohon,
			&pelaksanaId, &pegawaiId, &pelaksanaNip, &namaPegawai,
			&sasaranId, &namaSasaranOpd, &tahunAwalSasaran, &tahunAkhirSasaran,
			&jenisPeriodeSasaran, &idTujuanOpd,
			&indikatorId, &kodeIndikator, &indikatorNama,
			&rumusPerhitungan, &sumberData, &definisiOperasional, &indikatorJenis,
			&targetId, &targetValue, &satuan, &tahunTarget,
		); err != nil {
			return nil, err
		}
		// ── Pokin ──────────────────────────────────────────────
		if _, exists := pokinMap[pokinId]; !exists {
			pokinMap[pokinId] = &domain.SasaranOpd{
				IdPohon: pokinId, NamaPohon: namaPohon, KodeOpd: kodeOpd,
				JenisPohon: jenisPohon, LevelPohon: levelPohon, TahunPohon: tahunPohon,
				Pelaksana: []domain.PelaksanaPokin{}, SasaranOpd: []domain.SasaranOpdDetail{},
			}
			pokinOrder = append(pokinOrder, pokinId)
		}
		pokin := pokinMap[pokinId]
		// ── Pelaksana ──────────────────────────────────────────
		if pelaksanaId.Valid {
			plKey := fmt.Sprintf("%d-%s", pokinId, pelaksanaId.String)
			if !pelaksanaSet[plKey] {
				pelaksanaSet[plKey] = true
				pokin.Pelaksana = append(pokin.Pelaksana, domain.PelaksanaPokin{
					Id: pelaksanaId.String, PegawaiId: pegawaiId.String,
					Nip: pelaksanaNip.String, NamaPegawai: namaPegawai.String,
				})
			}
		}
		if !sasaranId.Valid {
			continue // pohon tanpa sasaran — tetap masuk hasil
		}
		// ── Sasaran (O(1) via map) ─────────────────────────────
		sasKey := fmt.Sprintf("%d-%d", pokinId, sasaranId.Int64)
		if _, exists := sasaranMap[sasKey]; !exists {
			newSas := domain.SasaranOpdDetail{
				Id: int(sasaranId.Int64), IdPohon: pokinId,
				NamaSasaranOpd: namaSasaranOpd.String,
				IdTujuanOpd:    int(idTujuanOpd.Int64),
				TahunAwal:      tahunAwalSasaran.String,
				TahunAkhir:     tahunAkhirSasaran.String,
				JenisPeriode:   jenisPeriodeSasaran.String,
				Indikator:      []domain.Indikator{},
			}
			pokin.SasaranOpd = append(pokin.SasaranOpd, newSas)
			sasaranMap[sasKey] = &pokin.SasaranOpd[len(pokin.SasaranOpd)-1]
		}
		sasPtr := sasaranMap[sasKey]
		if !indikatorId.Valid {
			continue // sasaran tanpa indikator — tetap masuk hasil
		}
		// ── Indikator (O(1) via map) ───────────────────────────
		indKey := fmt.Sprintf("%s-%s", sasKey, indikatorId.String)
		if _, exists := indikatorMap[indKey]; !exists {
			newInd := domain.Indikator{
				Id:                  indikatorId.String,
				KodeIndikator:       kodeIndikator.String,
				Indikator:           indikatorNama.String,
				RumusPerhitungan:    rumusPerhitungan,
				SumberData:          sumberData,
				DefinisiOperasional: definisiOperasional,
				Jenis:               indikatorJenis.String,
				Target:              []domain.Target{},
			}
			sasPtr.Indikator = append(sasPtr.Indikator, newInd)
			indikatorMap[indKey] = &sasPtr.Indikator[len(sasPtr.Indikator)-1]
		}
		indPtr := indikatorMap[indKey]
		// ── Target ─────────────────────────────────────────────
		if targetId.Valid {
			indPtr.Target = append(indPtr.Target, domain.Target{
				Id: targetId.String, IndikatorId: kodeIndikator.String,
				Target: targetValue.String, Satuan: satuan.String, Tahun: tahunTarget.String,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var result []domain.SasaranOpd
	for _, id := range pokinOrder {
		pokin := pokinMap[id]
		if generateFullSlot {
			// Renstra: buat slot target untuk setiap tahun dalam range
			for si := range pokin.SasaranOpd {
				tAwal, _ := strconv.Atoi(pokin.SasaranOpd[si].TahunAwal)
				tAkhir, _ := strconv.Atoi(pokin.SasaranOpd[si].TahunAkhir)
				for ii := range pokin.SasaranOpd[si].Indikator {
					ind := &pokin.SasaranOpd[si].Indikator[ii]
					existing := make(map[string]domain.Target, len(ind.Target))
					for _, t := range ind.Target {
						if t.Id != "" {
							existing[t.Tahun] = t
						}
					}
					slots := make([]domain.Target, 0, tAkhir-tAwal+1)
					for y := tAwal; y <= tAkhir; y++ {
						ys := strconv.Itoa(y)
						if t, ok := existing[ys]; ok {
							slots = append(slots, t)
						} else {
							slots = append(slots, domain.Target{
								IndikatorId: ind.KodeIndikator, Tahun: ys,
							})
						}
					}
					ind.Target = slots
				}
			}
		}
		// Ranwal/Rankhir: tidak perlu slot — INNER JOIN sudah jamin target ada
		result = append(result, *pokin)
	}
	return result, nil
}

func (r *SasaranOpdRepositoryImpl) FindStrategicArahKebijakan(ctx context.Context, tx *sql.Tx, kodeOpd, tahun, jenisPeriode string) ([]domain.StrategicRow, error) {

	query := `
	SELECT
		pk.kode_opd,
		COALESCE(to_opd.tujuan, '')        AS tujuan,
		COALESCE(so.nama_sasaran_opd, '')  AS sasaran,
		COALESCE(pk.nama_pohon, '')        AS strategi,
		COALESCE(pk.tahun, 0) 		   AS tahun_strategi,
		COALESCE(pk_child.id, 0)           AS id_tactical,
		COALESCE(pk_child.nama_pohon, '')  AS tactical,
		COALESCE(pk_child.tahun, 0)        AS tahun_tactical,
		COALESCE(pk_child2.nama_pohon, '') AS operasional,
		COALESCE(pk_child2.tahun, 0) AS tahun_operasional,
		COALESCE(tak.id, 0)              AS id_arah_kebijakan,
    	COALESCE(tak.pokin_id, 0)        AS arah_pokin_id,
    	COALESCE(tak.arah_kebijakan, '') AS arah_kebijakan

	FROM tb_sasaran_opd so
	JOIN tb_pohon_kinerja pk 
		ON so.pokin_id = pk.id

	LEFT JOIN tb_pohon_kinerja pk_child 
		ON pk_child.parent = pk.id 
		AND pk_child.level_pohon = 5

	LEFT JOIN tb_pohon_kinerja pk_child2 
		ON pk_child2.parent = pk_child.id 
		AND pk_child2.level_pohon = 6

	LEFT JOIN tb_tujuan_opd to_opd 
		ON so.id_tujuan_opd = to_opd.id

	LEFT JOIN tb_arah_kebijakan tak 
		ON pk_child.id = tak.pokin_id

	WHERE pk.kode_opd = ?
	  AND pk.level_pohon = 4
	  AND LOWER(TRIM(so.jenis_periode)) = LOWER(TRIM(?))
	  AND CAST(so.tahun_awal AS SIGNED) <= CAST(? AS SIGNED)
	  AND CAST(so.tahun_akhir AS SIGNED) >= CAST(? AS SIGNED)

	ORDER BY 
		to_opd.tujuan,
		so.nama_sasaran_opd,
		pk.nama_pohon,
		pk_child.nama_pohon,
		pk_child2.nama_pohon
	`

	rows, err := tx.QueryContext(ctx, query,
		kodeOpd, jenisPeriode, tahun, tahun,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.StrategicRow

	for rows.Next() {
		var row domain.StrategicRow

		err := rows.Scan(
			&row.KodeOpd,
			&row.NamaTujuanOpd,
			&row.NamaSasaranOpd,
			&row.NamaStrategi,
			&row.TahunStrategi,
			&row.IdTactical,
			&row.NamaTactical,
			&row.TahunTactical,
			&row.NamaOperasional,
			&row.TahunOperasional,
			&row.ArahKebijakan.ID,
			&row.ArahKebijakan.PokinId,
			&row.ArahKebijakan.Arah,
		)
		if err != nil {
			return nil, err
		}

		results = append(results, row)
	}

	return results, nil
}

func (r *SasaranOpdRepositoryImpl) CreateRenjaIndikator(
	ctx context.Context, tx *sql.Tx,
	sasaranOpdId int, indikators []domain.Indikator,
) error {
	for _, ind := range indikators {
		_, err := tx.ExecContext(ctx, `
            INSERT INTO tb_indikator_matrix
                (kode_indikator, sasaran_opd_id, indikator, rumus_perhitungan,
                 sumber_data, definisi_operasional, jenis)
            VALUES (?, ?, ?, ?, ?, ?, ?)`,
			ind.KodeIndikator, sasaranOpdId,
			ind.Indikator, ind.RumusPerhitungan.String,
			ind.SumberData.String, ind.DefinisiOperasional.String, ind.Jenis,
		)
		if err != nil {
			return err
		}
		// 1 target per indikator
		t := ind.Target[0]
		_, err = tx.ExecContext(ctx,
			"INSERT INTO tb_target (id, indikator_id, target, satuan, tahun) VALUES (?, ?, ?, ?, ?)",
			t.Id, ind.KodeIndikator, t.Target, t.Satuan, t.Tahun,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// UPDATE: hanya UPDATE, kode_indikator wajib ada
func (r *SasaranOpdRepositoryImpl) UpdateRenjaIndikator(
	ctx context.Context, tx *sql.Tx,
	indikators []domain.Indikator,
) error {
	for _, ind := range indikators {
		_, err := tx.ExecContext(ctx, `
            UPDATE tb_indikator_matrix
            SET indikator = ?, rumus_perhitungan = ?, sumber_data = ?,
                definisi_operasional = ?, jenis = ?
            WHERE kode_indikator = ?`,
			ind.Indikator, ind.RumusPerhitungan.String,
			ind.SumberData.String, ind.DefinisiOperasional.String,
			ind.Jenis, ind.KodeIndikator,
		)
		if err != nil {
			return err
		}
		// DELETE target lama yang sama tahunnya + INSERT baru
		t := ind.Target[0]
		_, err = tx.ExecContext(ctx,
			"DELETE FROM tb_target WHERE indikator_id = ? AND tahun = ?",
			ind.KodeIndikator, t.Tahun,
		)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			"INSERT INTO tb_target (id, indikator_id, target, satuan, tahun) VALUES (?, ?, ?, ?, ?)",
			t.Id, ind.KodeIndikator, t.Target, t.Satuan, t.Tahun,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *SasaranOpdRepositoryImpl) DeleteIndikatorTargetRenja(ctx context.Context, tx *sql.Tx, indikatorId string) error {
	// 1. Hapus Child terlebih dahulu (tb_target)
	_, err := tx.ExecContext(ctx, "DELETE FROM tb_target WHERE indikator_id = ?", indikatorId)
	if err != nil {
		return err
	}

	// 2. Hapus Parent (tb_indikator_matrix)
	_, err = tx.ExecContext(ctx, "DELETE FROM tb_indikator_matrix WHERE kode_indikator = ?", indikatorId)
	if err != nil {
		return err
	}

	return nil
}

func (r *SasaranOpdRepositoryImpl) FindIndikatorByKodeIndikator(
	ctx context.Context, tx *sql.Tx, kodeIndikator string,
) (domain.Indikator, error) {
	row := tx.QueryRowContext(ctx, `
        SELECT kode_indikator,
               COALESCE(indikator, ''),
               COALESCE(rumus_perhitungan, ''),
               COALESCE(sumber_data, ''),
               COALESCE(definisi_operasional, ''),
               COALESCE(jenis, '')
        FROM tb_indikator_matrix
        WHERE kode_indikator = ?`,
		kodeIndikator,
	)
	var indikator domain.Indikator
	err := row.Scan(
		&indikator.KodeIndikator,
		&indikator.Indikator,
		&indikator.RumusPerhitungan,
		&indikator.SumberData,
		&indikator.DefinisiOperasional,
		&indikator.Jenis,
	)
	if err != nil {
		return domain.Indikator{}, err
	}
	return indikator, nil
}

func (repository *SasaranOpdRepositoryImpl) FindByIdOnly(ctx context.Context, tx *sql.Tx, id int) (*domain.SasaranOpd, error) {
	script := `
    SELECT DISTINCT
        pk.id as pokin_id,
        pk.nama_pohon,
        pk.kode_opd,
        od.nama_opd,
        pk.jenis_pohon,
        pk.level_pohon,
        pk.tahun as tahun_pohon,
        pp.id as pelaksana_id,
        pp.pegawai_id,
        p.nip as pelaksana_nip,
        p.nama as nama_pegawai,
        so.id as sasaran_id,
        so.nama_sasaran_opd,
        so.tahun_awal,
        so.tahun_akhir,
        so.jenis_periode,
        so.id_tujuan_opd
    FROM tb_sasaran_opd so
    JOIN tb_pohon_kinerja pk ON so.pokin_id = pk.id
    LEFT JOIN tb_operasional_daerah od ON pk.kode_opd = od.kode_opd
    LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
    LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
    WHERE so.id = ?`

	rows, err := tx.QueryContext(ctx, script, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sasaranOpd *domain.SasaranOpd
	pelaksanaMap := make(map[string]bool)

	for rows.Next() {
		var (
			pokinId, levelPohon                  int
			namaPohon, kodeOpd, namaOpd          string
			jenisPohon, tahunPohon               string
			pelaksanaId, pegawaiId, pelaksanaNip sql.NullString
			namaPegawai                          sql.NullString
			sasaranId                            sql.NullInt64
			namaSasaranOpd                       sql.NullString
			idTujuanOpd                          sql.NullInt64
			tahunAwalSasaran, tahunAkhirSasaran  sql.NullString
			jenisPeriodeSasaran                  sql.NullString
		)

		err := rows.Scan(
			&pokinId,
			&namaPohon,
			&kodeOpd,
			&namaOpd,
			&jenisPohon,
			&levelPohon,
			&tahunPohon,
			&pelaksanaId,
			&pegawaiId,
			&pelaksanaNip,
			&namaPegawai,
			&sasaranId, &namaSasaranOpd,
			&tahunAwalSasaran, &tahunAkhirSasaran,
			&jenisPeriodeSasaran,
			&idTujuanOpd,
		)
		if err != nil {
			return nil, err
		}

		// Inisialisasi SasaranOpd jika belum ada
		if sasaranOpd == nil {
			sasaranOpd = &domain.SasaranOpd{
				Id:         pokinId,
				IdPohon:    pokinId,
				NamaPohon:  namaPohon,
				KodeOpd:    kodeOpd,
				NamaOpd:    namaOpd,
				JenisPohon: jenisPohon,
				LevelPohon: levelPohon,
				TahunPohon: tahunPohon,
				Pelaksana:  make([]domain.PelaksanaPokin, 0),
				SasaranOpd: make([]domain.SasaranOpdDetail, 0),
			}

			// Tambahkan SasaranOpdDetail
			sasaranDetail := domain.SasaranOpdDetail{
				Id:             int(sasaranId.Int64),
				IdPohon:        pokinId,
				NamaSasaranOpd: namaSasaranOpd.String,
				TahunAwal:      tahunAwalSasaran.String,
				TahunAkhir:     tahunAkhirSasaran.String,
				JenisPeriode:   jenisPeriodeSasaran.String,
				IdTujuanOpd:    int(idTujuanOpd.Int64),
				Indikator:      make([]domain.Indikator, 0),
			}
			sasaranOpd.SasaranOpd = append(sasaranOpd.SasaranOpd, sasaranDetail)
		}

		// Proses Pelaksana
		if pelaksanaId.Valid && pegawaiId.Valid && pelaksanaNip.Valid && namaPegawai.Valid {
			pelaksanaKey := fmt.Sprintf("%d-%s", pokinId, pelaksanaId.String)
			if !pelaksanaMap[pelaksanaKey] {
				pelaksanaMap[pelaksanaKey] = true
				sasaranOpd.Pelaksana = append(sasaranOpd.Pelaksana, domain.PelaksanaPokin{
					Id:          pelaksanaId.String,
					PegawaiId:   pegawaiId.String,
					Nip:         pelaksanaNip.String,
					NamaPegawai: namaPegawai.String,
				})
			}
		}
	}

	if sasaranOpd == nil {
		return nil, errors.New("sasaran opd not found")
	}

	return sasaranOpd, nil
}

func (repository *SasaranOpdRepositoryImpl) FindIndikatorTargetsBySasaranIds(
	ctx context.Context,
	tx *sql.Tx,
	sasaranIds []int,
) ([]domain.Indikator, error) {

	if len(sasaranIds) == 0 {
		return []domain.Indikator{}, nil
	}

	// buat placeholder (?, ?, ?, ...)
	placeholders := make([]string, len(sasaranIds))
	args := make([]any, len(sasaranIds))

	for i, id := range sasaranIds {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT ind.id, ind.indikator, ind.sasaran_opd_id,
                     ind.rumus_perhitungan, ind.sumber_data,
                     tar.id, tar.target, tar.satuan, tar.tahun, tar.jenis
		FROM tb_indikator ind
                LEFT JOIN tb_target tar ON tar.indikator_id = ind.id
		WHERE ind.sasaran_opd_id IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indikatorMap := make(map[string]*domain.Indikator)

	for rows.Next() {
		var (
			indId         string
			indikatorName string
			sasaranOpdId  int

			rumusPerhitunganNS sql.NullString
			sumberDataNS       sql.NullString
			tarIdNS            sql.NullString
			targetNS           sql.NullString
			satuanNS           sql.NullString
			tahunNS            sql.NullString
			jenisNS            sql.NullString
		)

		err := rows.Scan(
			&indId,
			&indikatorName,
			&sasaranOpdId,
			&rumusPerhitunganNS,
			&sumberDataNS,
			&tarIdNS,
			&targetNS,
			&satuanNS,
			&tahunNS,
			&jenisNS,
		)
		if err != nil {
			return nil, err
		}

		// 🔹 ambil / buat indikator
		ind, exists := indikatorMap[indId]
		if !exists {
			ind = &domain.Indikator{
				Id:               indId,
				Indikator:        indikatorName,
				SasaranOpdId:     sasaranOpdId,
				RumusPerhitungan: rumusPerhitunganNS,
				SumberData:       sumberDataNS,
				Target:           []domain.Target{},
			}
			indikatorMap[indId] = ind
		}

		// 🔹 kalau ada target, append
		if tarIdNS.Valid {
			target := domain.Target{
				Id: tarIdNS.String,
			}

			if targetNS.Valid {
				target.Target = targetNS.String
			}
			if satuanNS.Valid {
				target.Satuan = satuanNS.String
			}
			if tahunNS.Valid {
				target.Tahun = tahunNS.String
			}
			if jenisNS.Valid {
				target.Jenis = jenisNS.String
			}

			ind.Target = append(ind.Target, target)
		}
	}

	result := make([]domain.Indikator, 0, len(indikatorMap))
	for _, v := range indikatorMap {
		result = append(result, *v)
	}

	return result, nil
}

func (repository *SasaranOpdRepositoryImpl) FindIndikatorTargetsRenstraBySasaranIds(
	ctx context.Context,
	tx *sql.Tx,
	sasaranIds []int,
) ([]domain.Indikator, error) {

	if len(sasaranIds) == 0 {
		return []domain.Indikator{}, nil
	}

	// buat placeholder (?, ?, ?, ...)
	placeholders := make([]string, len(sasaranIds))
	args := make([]any, len(sasaranIds))

	for i, id := range sasaranIds {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT ind.kode_indikator, ind.indikator, ind.sasaran_opd_id,
                     ind.rumus_perhitungan, ind.sumber_data,
                     ind.definisi_operasional,
                     tar.id, tar.target, tar.satuan, tar.tahun, tar.jenis
		FROM tb_indikator_matrix ind
                LEFT JOIN tb_target tar ON tar.indikator_id = ind.kode_indikator
		WHERE ind.jenis = "renstra" AND ind.sasaran_opd_id IN (%s)
	`, strings.Join(placeholders, ","))

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indikatorMap := make(map[string]*domain.Indikator)

	for rows.Next() {
		var (
			indId                 string
			indikatorName         string
			sasaranOpdId          int
			rumusPerhitunganNS    sql.NullString
			sumberDataNS          sql.NullString
			definisiOperasionalNS sql.NullString

			tarIdNS  sql.NullString
			targetNS sql.NullString
			satuanNS sql.NullString
			tahunNS  sql.NullString
			jenisNS  sql.NullString
		)

		err := rows.Scan(
			&indId,
			&indikatorName,
			&sasaranOpdId,
			&rumusPerhitunganNS,
			&sumberDataNS,
			&definisiOperasionalNS,
			&tarIdNS,
			&targetNS,
			&satuanNS,
			&tahunNS,
			&jenisNS,
		)
		if err != nil {
			return nil, err
		}

		// 🔹 ambil / buat indikator
		ind, exists := indikatorMap[indId]
		if !exists {
			ind = &domain.Indikator{
				Id:                  indId,
				KodeIndikator:       indId,
				Indikator:           indikatorName,
				SasaranOpdId:        sasaranOpdId,
				RumusPerhitungan:    rumusPerhitunganNS,
				DefinisiOperasional: definisiOperasionalNS,
				SumberData:          sumberDataNS,
				Target:              []domain.Target{},
			}
			indikatorMap[indId] = ind
		}

		// 🔹 kalau ada target, append
		if tarIdNS.Valid {
			target := domain.Target{
				Id: tarIdNS.String,
			}

			if targetNS.Valid {
				target.Target = targetNS.String
			}
			if satuanNS.Valid {
				target.Satuan = satuanNS.String
			}
			if tahunNS.Valid {
				target.Tahun = tahunNS.String
			}
			if jenisNS.Valid {
				target.Jenis = jenisNS.String
			}

			ind.Target = append(ind.Target, target)
		}
	}

	result := make([]domain.Indikator, 0, len(indikatorMap))
	for _, v := range indikatorMap {
		result = append(result, *v)
	}

	return result, nil
}

func (repository *SasaranOpdRepositoryImpl) FindAllOnly(ctx context.Context, tx *sql.Tx, KodeOpd string, tahunAwal string, tahunAkhir string, jenisPeriode string) ([]domain.SasaranOpd, error) {
	script := `
    SELECT DISTINCT
        pk.id as pokin_id,
        pk.nama_pohon,
        pk.kode_opd,
        pk.jenis_pohon,
        pk.level_pohon,
        pk.tahun as tahun_pohon,
        pp.id as pelaksana_id,
        pp.pegawai_id,
        p.nip as pelaksana_nip,
        p.nama as nama_pegawai,
        so.id as sasaran_id,
        so.nama_sasaran_opd,
        so.tahun_awal,
        so.tahun_akhir,
        so.jenis_periode,
        so.id_tujuan_opd
    FROM tb_pohon_kinerja pk
    LEFT JOIN tb_pelaksana_pokin pp ON pk.id = pp.pohon_kinerja_id
    LEFT JOIN tb_pegawai p ON pp.pegawai_id = p.id
    LEFT JOIN (
        SELECT * FROM tb_sasaran_opd
        WHERE tahun_awal = ?
        AND tahun_akhir = ?
        AND jenis_periode = ?
    ) so ON pk.id = so.pokin_id
    WHERE pk.level_pohon = 4 AND pk.parent = 0
    AND pk.kode_opd = ?
    AND CAST(pk.tahun AS UNSIGNED) BETWEEN CAST(? AS UNSIGNED) AND CAST(? AS UNSIGNED)
    ORDER BY pk.nama_pohon ASC, so.nama_sasaran_opd ASC`

	rows, err := tx.QueryContext(ctx, script,
		tahunAwal, tahunAkhir, jenisPeriode,
		KodeOpd,
		tahunAwal, tahunAkhir,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pokinMap := make(map[int]*domain.SasaranOpd)
	pelaksanaMap := make(map[string]bool)

	for rows.Next() {
		var (
			pokinId, levelPohon                  int
			namaPohon, kodeOpd                   string
			jenisPohon, tahunPohon               string
			pelaksanaId, pegawaiId, pelaksanaNip sql.NullString
			namaPegawai                          sql.NullString
			sasaranId                            sql.NullInt64
			namaSasaranOpd                       sql.NullString
			idTujuanOpd                          sql.NullInt64
			tahunAwalSasaran, tahunAkhirSasaran  sql.NullString
			jenisPeriodeSasaran                  sql.NullString
		)

		err := rows.Scan(
			&pokinId, &namaPohon, &kodeOpd, &jenisPohon, &levelPohon, &tahunPohon,
			&pelaksanaId, &pegawaiId, &pelaksanaNip, &namaPegawai,
			&sasaranId, &namaSasaranOpd,
			&tahunAwalSasaran, &tahunAkhirSasaran, &jenisPeriodeSasaran,
			&idTujuanOpd,
		)
		if err != nil {
			return nil, err
		}

		// Proses SasaranOpd
		sasaranOpd, exists := pokinMap[pokinId]
		if !exists {
			sasaranOpd = &domain.SasaranOpd{
				Id:         pokinId,
				IdPohon:    pokinId,
				NamaPohon:  namaPohon,
				KodeOpd:    kodeOpd,
				JenisPohon: jenisPohon,
				LevelPohon: levelPohon,
				TahunPohon: tahunPohon,
				Pelaksana:  make([]domain.PelaksanaPokin, 0),
				SasaranOpd: make([]domain.SasaranOpdDetail, 0),
			}
			pokinMap[pokinId] = sasaranOpd
		}

		// Proses Pelaksana
		if pelaksanaId.Valid && pegawaiId.Valid && pelaksanaNip.Valid && namaPegawai.Valid {
			pelaksanaKey := fmt.Sprintf("%d-%s", pokinId, pelaksanaId.String)
			if !pelaksanaMap[pelaksanaKey] {
				pelaksanaMap[pelaksanaKey] = true
				sasaranOpd.Pelaksana = append(sasaranOpd.Pelaksana, domain.PelaksanaPokin{
					Id:          pelaksanaId.String,
					PegawaiId:   pegawaiId.String,
					Nip:         pelaksanaNip.String,
					NamaPegawai: namaPegawai.String,
				})
			}
		}

		// Proses Sasaran OPD jika ada
		if sasaranId.Valid && namaSasaranOpd.Valid {
			// Cek apakah sasaran OPD sudah ada di slice
			var sasaranExists bool

			for i := range sasaranOpd.SasaranOpd {
				if sasaranOpd.SasaranOpd[i].Id == int(sasaranId.Int64) {
					sasaranExists = true
					break
				}
			}

			if !sasaranExists {
				newSasaran := domain.SasaranOpdDetail{
					Id:             int(sasaranId.Int64),
					IdPohon:        pokinId,
					NamaSasaranOpd: namaSasaranOpd.String,
					TahunAwal:      tahunAwalSasaran.String,
					TahunAkhir:     tahunAkhirSasaran.String,
					JenisPeriode:   jenisPeriodeSasaran.String,
					IdTujuanOpd:    int(idTujuanOpd.Int64),
					Indikator:      make([]domain.Indikator, 0),
				}
				sasaranOpd.SasaranOpd = append(sasaranOpd.SasaranOpd, newSasaran)
			}

		}
	}

	// Konversi ke slice
	var result []domain.SasaranOpd
	for _, sasaranOpd := range pokinMap {
		result = append(result, *sasaranOpd)
	}

	return result, rows.Err()
}

func (repository *SasaranOpdRepositoryImpl) HideSasaranOpdView(ctx context.Context, tx *sql.Tx, idPokin int) error {
	script := `
		INSERT INTO tb_sasaran_opd_view (id_pokin, is_hide)
		VALUES (?, 1)
		ON DUPLICATE KEY UPDATE is_hide = 1
	`
	_, err := tx.ExecContext(ctx, script, idPokin)
	return err
}

func (repository *SasaranOpdRepositoryImpl) UnhideSasaranOpdView(ctx context.Context, tx *sql.Tx, idPokin int) error {
	script := `UPDATE tb_sasaran_opd_view SET is_hide = 0 WHERE id_pokin = ?`
	_, err := tx.ExecContext(ctx, script, idPokin)
	return err
}

// FindSasaranTujuanByPokinIdsBatch mengambil ringkasan nama sasaran OPD, tujuan OPD,
// dan bidang urusan secara batch berdasarkan pokin_id strategic level 4.
// Satu query dengan JOIN ke tb_tujuan_opd dan tb_bidang_urusan agar efisien.
func (repository *SasaranOpdRepositoryImpl) FindSasaranTujuanByPokinIdsBatch(
	ctx context.Context, tx *sql.Tx, pokinIds []int,
) (map[int][]domain.SasaranPokinInfo, error) {
	if len(pokinIds) == 0 {
		return map[int][]domain.SasaranPokinInfo{}, nil
	}

	placeholders := strings.Repeat("?,", len(pokinIds))
	placeholders = placeholders[:len(placeholders)-1]

	query := fmt.Sprintf(`
		SELECT
			so.pokin_id,
			COALESCE(so.id_tujuan_opd, 0)        AS id_tujuan_opd,
			so.nama_sasaran_opd,
			COALESCE(t.tujuan, '')               AS nama_tujuan_opd,
			COALESCE(t.kode_bidang_urusan, '')   AS kode_bidang_urusan,
			COALESCE(b.nama_bidang_urusan, '')   AS nama_bidang_urusan
		FROM tb_sasaran_opd so
		LEFT JOIN tb_tujuan_opd t  ON so.id_tujuan_opd = t.id
		LEFT JOIN tb_bidang_urusan b ON t.kode_bidang_urusan = b.kode_bidang_urusan
		WHERE so.pokin_id IN (%s)
		ORDER BY so.pokin_id, so.id_tujuan_opd, so.id
	`, placeholders)

	args := make([]interface{}, len(pokinIds))
	for i, id := range pokinIds {
		args[i] = id
	}

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int][]domain.SasaranPokinInfo)
	for rows.Next() {
		var pokinId int
		var info domain.SasaranPokinInfo
		if err := rows.Scan(
			&pokinId,
			&info.IdTujuanOpd,
			&info.NamaSasaranOpd,
			&info.NamaTujuanOpd,
			&info.KodeBidangUrusan,
			&info.NamaBidangUrusan,
		); err != nil {
			return nil, err
		}
		result[pokinId] = append(result[pokinId], info)
	}
	return result, rows.Err()
}

func (repository *SasaranOpdRepositoryImpl) GetIsHideByPokinIds(ctx context.Context, tx *sql.Tx, pokinIds []int) (map[int]bool, error) {
	result := make(map[int]bool)
	if len(pokinIds) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(pokinIds))
	args := make([]interface{}, len(pokinIds))
	for i, id := range pokinIds {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(
		"SELECT id_pokin, is_hide FROM tb_sasaran_opd_view WHERE id_pokin IN (%s)",
		strings.Join(placeholders, ","),
	)

	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	for rows.Next() {
		var pokinId int
		var isHide bool
		if err := rows.Scan(&pokinId, &isHide); err != nil {
			return result, err
		}
		result[pokinId] = isHide
	}
	return result, rows.Err()
}

// GetKodeOpdTahunBySasaranId mengambil kode_opd dan tahun_awal dari sasaran OPD.
// Digunakan untuk validasi lock sebelum delete.
func (repository *SasaranOpdRepositoryImpl) GetKodeOpdTahunBySasaranId(
	ctx context.Context, tx *sql.Tx, id string,
) (kodeOpd, tahunAwal string, err error) {
	script := `
		SELECT pk.kode_opd, so.tahun_awal
		FROM tb_sasaran_opd so
		JOIN tb_pohon_kinerja pk ON so.pokin_id = pk.id
		WHERE so.id = ?`
	err = tx.QueryRowContext(ctx, script, id).Scan(&kodeOpd, &tahunAwal)
	return
}

func (repository *SasaranOpdRepositoryImpl) FindTargetByJenisTargetAndKodeIndikators(
	ctx context.Context, tx *sql.Tx,
	tahun, jenisTarget string, kodeIndikators []string,
) (map[string][]domain.Target, error) {
	const op = "sasaranopd_repository.FindTargetByJenisTargetAndKodeIndikators"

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

// ─────────────────────────────────────────────────────────────────
// Target-only CRUD helpers (ranwal / rankhir / penetapan)
// Indikator tetap dari renstra; hanya baris di tb_target yang dikelola.
// ─────────────────────────────────────────────────────────────────

func (repository *SasaranOpdRepositoryImpl) TargetOpdExistsByKey(
	ctx context.Context, tx *sql.Tx,
	kodeIndikator, tahun, jenis string,
) (bool, error) {
	var count int
	err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tb_target WHERE indikator_id = ? AND tahun = ? AND jenis = ?`,
		kodeIndikator, tahun, jenis,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *SasaranOpdRepositoryImpl) CreateTargetOpdSingle(
	ctx context.Context, tx *sql.Tx,
	t domain.Target,
) (domain.Target, error) {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO tb_target (id, indikator_id, target, satuan, tahun, jenis) VALUES (?, ?, ?, ?, ?, ?)`,
		t.Id, t.IndikatorId, t.Target, t.Satuan, t.Tahun, t.Jenis,
	)
	if err != nil {
		return domain.Target{}, err
	}
	return t, nil
}

func (repository *SasaranOpdRepositoryImpl) FindTargetOpdById(
	ctx context.Context, tx *sql.Tx,
	id string,
) (domain.Target, error) {
	var t domain.Target
	err := tx.QueryRowContext(ctx,
		`SELECT id, indikator_id,
		        COALESCE(target,'')  AS target,
		        COALESCE(satuan,'')  AS satuan,
		        COALESCE(tahun,'')   AS tahun,
		        COALESCE(jenis,'')   AS jenis
		 FROM tb_target WHERE id = ?`,
		id,
	).Scan(&t.Id, &t.IndikatorId, &t.Target, &t.Satuan, &t.Tahun, &t.Jenis)
	if err != nil {
		return domain.Target{}, err
	}
	return t, nil
}

func (repository *SasaranOpdRepositoryImpl) UpdateTargetOpdById(
	ctx context.Context, tx *sql.Tx,
	id, targetValue, satuan string,
) (domain.Target, error) {
	_, err := tx.ExecContext(ctx,
		`UPDATE tb_target SET target = ?, satuan = ? WHERE id = ?`,
		targetValue, satuan, id,
	)
	if err != nil {
		return domain.Target{}, err
	}
	return repository.FindTargetOpdById(ctx, tx, id)
}

func (repository *SasaranOpdRepositoryImpl) DeleteTargetOpdByJenis(
	ctx context.Context, tx *sql.Tx,
	kodeIndikator, tahun, jenis string,
) error {
	_, err := tx.ExecContext(ctx,
		`DELETE FROM tb_target WHERE indikator_id = ? AND tahun = ? AND jenis = ?`,
		kodeIndikator, tahun, jenis,
	)
	return err
}
