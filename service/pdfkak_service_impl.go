package service

import (
	"bytes"
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/model/web/dasarhukum"
	"ekak_kabupaten_madiun/model/web/gambaranumum"
	"ekak_kabupaten_madiun/model/web/permasalahan"
	"ekak_kabupaten_madiun/model/web/rencanakinerja"
	"ekak_kabupaten_madiun/model/web/subkegiatan"
	"ekak_kabupaten_madiun/repository"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
)

type PdfKakServiceImpl struct {
	ReviewRepository       repository.ReviewRepository
	DB                     *sql.DB
	PohonKinerjaRepository repository.PohonKinerjaRepository
	pegawaiRepository      repository.PegawaiRepository
	opdRepository          repository.OpdRepository

	RencanaKinerjaService  RencanaKinerjaService
}

func NewPdfKakServiceImpl(reviewRepository repository.ReviewRepository, db *sql.DB, pohonkinerjaRepository repository.PohonKinerjaRepository, pegawaiRepository repository.PegawaiRepository, opdRepository repository.OpdRepository, rencanaKinerjaService RencanaKinerjaService) *PdfKakServiceImpl {
	return &PdfKakServiceImpl{
		ReviewRepository:       reviewRepository,
		DB:                     db,
		PohonKinerjaRepository: pohonkinerjaRepository,
		pegawaiRepository:      pegawaiRepository,
		opdRepository:          opdRepository,
		RencanaKinerjaService: rencanaKinerjaService,
	}
}

func getNamaSubKegiatan(data []subkegiatan.SubKegiatanResponse) string {
    if len(data) == 0 {
		return "-"
	}

	return data[0].NamaSubKegiatan
}

func getNamaIndikator(data []rencanakinerja.IndikatorResponse) string {
    if len(data) == 0 {
        return "-"
    }

    return data[0].NamaIndikator
}

func getTargetIndikator(data []rencanakinerja.IndikatorResponse) string {
    if len(data) == 0 || len(data[0].Target) == 0 {
        return "-"
    }

    return data[0].Target[0].TargetIndikator
}

func getSatuanIndikator(data []rencanakinerja.IndikatorResponse) string {
    if len(data) == 0 || len(data[0].Target) == 0 {
        return "-"
    }

    return data[0].Target[0].SatuanIndikator
}

func getDasarHukum(data []dasarhukum.DasarHukumResponse) string {
	if len(data) == 0 {
		return "-"
	}

	var hasil []string

	for _, item := range data {
		teks := item.PeraturanTerkait

		if item.Uraian != "" {
			teks += " - " + item.Uraian
		}

		hasil = append(hasil, teks)
	}

	return strings.Join(hasil, "\n")
}

func getGambaranUmum(data []gambaranumum.GambaranUmumResponse) string {
	if len(data) == 0 {
		return "-"
	}

	var hasil []string

	for _, item := range data {
		if item.GambaranUmum != "" {
			hasil = append(hasil, item.GambaranUmum)
		}
	}

	if len(hasil) == 0 {
		return "-"
	}

	return strings.Join(hasil, "\n\n")
}

func getPermasalahan(data []permasalahan.PermasalahanRekinResponse) string {
	if len(data) == 0 {
		return "-"
	}

	var hasil []string

	for i, item := range data {
		if len(data) > 1 {
			hasil = append(hasil, fmt.Sprintf("%d. %s", i+1, item.Permasalahan))
		} else if item.Permasalahan != "" {
			hasil = append(hasil, item.Permasalahan)
		}

		if item.PenyebabInternal != "" {
			hasil = append(hasil, "Penyebab Internal:\n"+item.PenyebabInternal)
		}

		if item.PenyebabEksternal != "" {
			hasil = append(hasil, "Penyebab Eksternal:\n"+item.PenyebabEksternal)
		}
	}

	return strings.Join(hasil, "\n\n")
}

func (service *PdfKakServiceImpl) CetakPDFKak(ctx context.Context, pegawaiId string, rencanaKinerjaId string) ([]byte, error) {

	dataRincian, err := service.RencanaKinerjaService.FindAllRincianKak(
		ctx,
		pegawaiId,
		rencanaKinerjaId,
	)
	if err != nil {
		return nil, err
	}

	if len(dataRincian) == 0 {
		return nil, fmt.Errorf("data rincian KAK tidak ditemukan")
	}

	rincian := dataRincian[0]
    rk := rincian.RencanaKinerja

    pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 12, 15)
	pdf.SetAutoPageBreak(true, 15)
	pdf.SetTitle("Kerangka Acuan Kerja - Evaluasi Kinerja Perangkat Daerah", false)
	pdf.SetAuthor("Pemerintah Daerah", false)

	// ---------------- HALAMAN 1 ----------------
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 7, "KERANGKA ACUAN KERJA/ TERM OF REFERENCE", "", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	// pdf.CellFormat(0, 6, "KELUARAN (OUTPUT) KEGIATAN TA 2023_perubahan", "", 1, "C", false, 0, "")
	judul := fmt.Sprintf("KELUARAN (OUTPUT) KEGIATAN TA %s_perubahan", rk.Tahun)
	pdf.CellFormat(0, 6, judul, "", 1, "C", false, 0, "")
	pdf.Ln(8)

	identity := [][2]string{
		{"Perangkat Daerah", rk.KodeOpd.NamaOpd},
		{"Program", "PROGRAM PENUNJANG URUSAN PEMERINTAHAN DAERAH KABUPATEN/KOTA"},
		{"Indikator Kinerja Program", "Nilai SAKIP"},
		{"Target", "80,01"},
		{"Satuan", "Skor"},
		{"Kegiatan", "Perencanaan, Penganggaran, dan Evaluasi Kinerja Perangkat Daerah"},
		{"Indikator Kinerja Kegiatan (Output)", "Nilai Indeks Reformasi Birokrasi Perangkat Daerah"},
		{"Target", "100"},
		{"Satuan", "prosentase"},
		{"Sub Kegiatan", getNamaSubKegiatan(rincian.SubKegiatan)},
		{"Indikator Kinerja Sub Kegiatan (Output)", getNamaIndikator(rk.Indikator)},
		{"Target", getTargetIndikator(rk.Indikator)},
		{"Satuan", getSatuanIndikator(rk.Indikator)},
		{"Jumlah Sasaran/Rencana Kinerja", "2"},
		{"Pagu Anggaran", "Rp. 108,944,000.0"},
	}
	for _, v := range identity {
		labelValue(pdf, v[0], v[1], 5.5)
	}
	pdf.Ln(5)

	sectionTitle(pdf, "1.", rk.NamaRencanaKinerja)
	kakLabelValue(pdf, "Indikator Kinerja (Output)", getNamaIndikator(rk.Indikator), 5, 9)
	kakLabelValue(pdf, "Target", getTargetIndikator(rk.Indikator), 5, 9)
	kakLabelValue(pdf, "Satuan", getSatuanIndikator(rk.Indikator), 5, 9)
	kakLabelValue(pdf, "a. Dasar Hukum", getDasarHukum(rincian.DasarHukum), 5, 9)
	kakLabelValue(pdf, "b. Gambaran Umum", getGambaranUmum(rincian.GambaranUmum), 5, 9)
	kakLabelValue(pdf, "c. Penerima Manfaat", "BAPPPEDA", 5, 9)
	kakLabelValue(pdf, "d. Data Terpilah", "jumlah ASN 29 orang", 5, 9)
	kakLabelValue(pdf, "e. Permasalahan", getPermasalahan(rincian.Permasalahan), 5, 9)
	kakLabelValue(pdf, "f. Resiko", "data capaian kinerja tidak tersedia tepat waktu", 5, 9)

	// ---------------- HALAMAN 2 ----------------
	sectionTitle(pdf, "g.", "Rencana Aksi dan Anggaran")

	var actionRows []actionRow

	for _, item := range rincian.RencanaAksi.RencanaAksi {
		var months [12]string

		// Default seluruh bulan "-"
		for i := range months {
			months[i] = "-"
		}

		// Isi bobot berdasarkan bulan dari API
		for _, pelaksanaan := range item.PelaksanaanRencanaAksi {
			bulanIndex := pelaksanaan.Bulan - 1

			if bulanIndex >= 0 && bulanIndex < 12 {
				if pelaksanaan.Bobot > 0 {
					months[bulanIndex] = strconv.Itoa(pelaksanaan.Bobot)
				}
			}
		}

		actionRows = append(actionRows, actionRow{
			name:   item.NamaRencanaAksi,
			months: months,
			total:  strconv.Itoa(item.TotalBobotRencanaAksi),
			budget: "-",
			note:   "-",
		})
	}

	drawActionTable(
		pdf,
		actionRows,
		fmt.Sprintf("Total sasaran ini adalah %d bulan", rincian.RencanaAksi.WaktuDibutuhkan),
		strconv.Itoa(rincian.RencanaAksi.TotalKeseluruhan),
		"-",
	)

	pdf.Ln(5)
	sectionTitle(pdf, "h.", "Usulan yang terakomodir")

	var proposalRows []proposalRow

	for i, item := range rincian.Usulan {
		kind := item.JenisUsulan

		// Ubah jenis usulan menjadi label yang lebih mudah dibaca
		switch kind {
		case "usulan_mandatori", "mandatori":
			kind = "Mandatori"
		case "musrebang":
			kind = "Musrenbang"
		case "pokok_pikiran":
			kind = "Pokok Pikiran"
		case "inisiatif":
			kind = "Inisiatif"
		}

		proposalRows = append(proposalRows, proposalRow{
			no:       strconv.Itoa(i + 1),
			kind:     kind,
			proposal: item.Usulan,
			issue:    item.Uraian,
			note:     item.PeraturanTerkait,
		})
	}

	drawProposalTable(pdf, proposalRows)

	pdf.Ln(8)
	sectionTitle(pdf, "2.", "Penyusunan Dokumen Rancangan Aplikasi Manajemen Resiko")
	kakLabelValue(pdf, "Indikator Kinerja (Output)", "jumlah dokumen", 5, 9)
	kakLabelValue(pdf, "Target", "1", 5, 9)
	kakLabelValue(pdf, "Satuan", "dokumen", 5, 9)
	kakLabelValue(pdf, "a. Dasar Hukum", "1. Peraturan Pemerintah Nomor 60 Tahun 2008 tentang Sistem Pengendalian Internal Pemerintah\n2. Peraturan BPKP Nomor 6 Tahun 2018 tentang pedoman pengawasan berbasis resiko", 5, 9)
	kakLabelValue(pdf, "b. Gambaran Umum", "Rancangan aplikasi pengelolaan resiko diperlukan dalam memandu programmer dalam membangun/mengembangkan sistem aplikasi pengelolaan resiko. Dengan adanya rancangan yang sudah matang, diharapkan pembangunan/pengembangan sistem aplikasi lebih mudah, cepat dan sesuai harapan inisiator.", 5, 9)
	kakLabelValue(pdf, "c. Penerima Manfaat", "Perangkat Daerah di lingkungan pemerintah Kota Madiun", 5, 9)
	kakLabelValue(pdf, "d. Data Terpilah", "29 Perangkat Daerah", 5, 9)
	kakLabelValue(pdf, "e. Permasalahan", "Belum seluruh Perangkat Daerah melakukan Penyusunan dokumen manajemen/pengelolaan resiko. BAPPEDA merupakan perangkat daerah sebagai koordinator dalam penyusunan pengelolaan resiko.\n\nPenyebab\n\n1. Internal\n\nCara penyusunan masih belum tersosialisasi kepada seluruh ASN dan metode penyusunannya masih manual yang masih menyulitkan.\n\n2. External\n\nPermintaan atas dokumen pengelolaan resiko pada SPIP.", 5, 9)
	// pdf.AddPage()
	kakLabelValue(pdf, "f. Resiko", "Dokumen pengelolaan resiko harus terintegrasi dengan renstra dan renja. Oleh karena itu, dengan penggunaan aplikasi, diharapkan penyusunan dilakukan dengan cepat dan tepat. Untuk membangun aplikasi tersebut, dibutuhkan design aplikasi terlebih dahulu, sehingga pembangunan/pengembangan aplikasi sesuai harapan inisiator.", 5, 9)

	// ---------------- HALAMAN 3 ----------------
	// pdf.AddPageFormat("L", fpdf.SizeType{Wd: 297, Ht: 210})
	// pdf.AddPage()
	sectionTitle(pdf, "g.", "Rencana Aksi dan Anggaran")
	drawActionTable(pdf, []actionRow{
		{"Rapat Koordinasi terkait rencana pengadaan", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "15", "-", "-"}, "15", "Rp. 2,664,000.0", "-"},
		{"Penyusunan KAK dan RAB", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "10", "-", "-"}, "10", "Rp. 0", "-"},
		{"Penyusunan Kontrak kerja", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "10", "-", "-"}, "10", "Rp. 0", "-"},
		{"pelaksanaan kegitan/kontrak", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "15", "40", "10"}, "65", "Rp. 100,000,000.0", "-"},
	}, "Total sasaran ini adalah 3 bulan", "100", "Rp. 102,664,000.0")

	pdf.Ln(5)
	sectionTitle(pdf, "h.", "Usulan yang terakomodir")
	drawProposalTable(pdf, []proposalRow{
		{"1", "Mandatori", "Penyusunan dokumen manajemen resiko", "Setiap rencana/sasaran kinerja dalam dokumen rencana kerja pemerintah daerah perlu dilakukan identifikasi, analisa resiko serta rencana tindak pengendaliannya", "1. Peraturan Pemerintah Nomor 60 Tahun 2008 tentang Sistem Pengendalian Internal Pemerintah\n2. Peraturan BPKP Nomor 6 Tahun 2018 tentang pedoman pengawasan berbasis resiko"},
	})

	signatureWidth := 100.0
	pageWidth, _ := pdf.GetPageSize()

	rightMargin := 15.0
	x := pageWidth - rightMargin - signatureWidth

	ensurePageSpace(pdf, 65)
	pdf.Ln(17)

	pdf.SetX(x)
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(signatureWidth, 6, "Madiun,       Oktober 2023", "", 1, "C", false, 0, "")

	pdf.SetX(x)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(signatureWidth, 5, "KEPALA", "", 1, "C", false, 0, "")

	pdf.SetX(x)
	pdf.CellFormat(signatureWidth, 5, "Badan Perencanaan, Penelitian dan Pengembangan Daerah", "", 1, "C", false, 0, "")

	pdf.Ln(17)

	pdf.SetX(x)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(signatureWidth, 5, "Ir. SUWARNO, M.Si", "", 1, "C", false, 0, "")

	pdf.SetX(x)
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(signatureWidth, 5, "Pembina Utama Muda", "", 1, "C", false, 0, "")

	pdf.SetX(x)
	pdf.CellFormat(signatureWidth, 5, "NIP. 196510161986031010", "", 1, "C", false, 0, "")

	// w.Header().Set("Content-Type", "application/pdf")
	// w.Header().Set("Content-Disposition", `inline; filename="kak-evaluasi-kinerja-dummy.pdf"`)
	// if err := pdf.Output(w); err != nil {
	// 	http.Error(w, "Gagal membuat PDF: "+err.Error(), http.StatusInternalServerError)
	// }

	var buffer bytes.Buffer

    err = pdf.Output(&buffer)
    if err != nil {
        return nil, err
    }

    return buffer.Bytes(), nil
	
}

func ensurePageSpace(pdf *fpdf.Fpdf, height float64) {
	_, pageH := pdf.GetPageSize()
	_, _, _, bottomMargin := pdf.GetMargins()

	if pdf.GetY()+height > pageH-bottomMargin {
		pdf.AddPage()
	}
}


func kakLabelValue(
	pdf *fpdf.Fpdf,
	label, value string,
	lineH, fontSize float64,
) {
	x := pdf.GetX()
	y := pdf.GetY()

	pageW, _ := pdf.GetPageSize()

	labelW := 47.0
	colonW := 5.0
	valueW := pageW - 30 - labelW - colonW

	pdf.SetFont("Arial", "", fontSize)

	labelLines := pdf.SplitText(label, labelW)
	valueLines := pdf.SplitText(value, valueW)

	maxLines := len(labelLines)
	if len(valueLines) > maxLines {
		maxLines = len(valueLines)
	}
	if maxLines < 1 {
		maxLines = 1
	}

	for i := 0; i < maxLines; i++ {
		ensurePageSpace(pdf, lineH)

		// Posisi halaman mungkin berubah setelah AddPage.
		y = pdf.GetY()

		if i < len(labelLines) {
			pdf.SetXY(x, y)
			pdf.CellFormat(
				labelW, lineH, labelLines[i],
				"", 0, "L", false, 0, "",
			)
		}

		if i == 0 {
			pdf.SetXY(x+labelW, y)
			pdf.CellFormat(
				colonW, lineH, ":",
				"", 0, "L", false, 0, "",
			)
		}

		if i < len(valueLines) {
			pdf.SetXY(x+labelW+colonW, y)
			pdf.CellFormat(
				valueW, lineH, valueLines[i],
				"", 0, "L", false, 0, "",
			)
		}

		pdf.SetXY(x, y+lineH)
	}

	pdf.SetXY(x, pdf.GetY()+1)
}

func labelValue(pdf *fpdf.Fpdf, label, value string, lineH float64) {
	x := pdf.GetX()

	labelW := 47.0
	valueW := 180 - labelW - 3

	pdf.SetFont("Arial", "", 9)

	labelLines := pdf.SplitText(label, labelW)
	valueLines := pdf.SplitText(":  "+value, valueW)

	maxLines := len(labelLines)
	if len(valueLines) > maxLines {
		maxLines = len(valueLines)
	}
	if maxLines < 1 {
		maxLines = 1
	}

	for i := 0; i < maxLines; i++ {
		ensurePageSpace(pdf, lineH)

		y := pdf.GetY()

		if i < len(labelLines) {
			pdf.SetXY(x, y)
			pdf.CellFormat(
				labelW, lineH, labelLines[i],
				"", 0, "L", false, 0, "",
			)
		}

		if i < len(valueLines) {
			pdf.SetXY(x+labelW+3, y)
			pdf.CellFormat(
				valueW, lineH, valueLines[i],
				"", 0, "L", false, 0, "",
			)
		}

		pdf.SetXY(x, y+lineH)
	}

	pdf.SetXY(x, pdf.GetY()+1)
}

func sectionTitle(pdf *fpdf.Fpdf, number, title string) {
	ensurePageSpace(pdf, 15)

	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(10, 6, number, "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 6, title, "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 9)
}

type actionRow struct {
	name   string
	months [12]string
	total  string
	budget string
	note   string
}

func drawActionTable(
	pdf *fpdf.Fpdf,
	rows []actionRow,
	totalLabel, total, budget string,
) {
	widths := []float64{7, 43}
	for i := 0; i < 12; i++ {
		widths = append(widths, 7)
	}
	widths = append(widths, 10, 22, 14)

	pageW, _ := pdf.GetPageSize()
	scale := pageW / 210.0

	for i := range widths {
		widths[i] *= scale
	}

	x0 := pdf.GetX()

	headerH := 12 * scale
	rowH := 9 * scale
	totalH := 8 * scale

	drawHeader := func() {
		y0 := pdf.GetY()

		pdf.SetFont("Arial", "B", 6*scale)

		pdf.SetXY(x0, y0)
		pdf.CellFormat(widths[0], headerH, "No", "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[1], headerH, "Tahapan Kerja", "1", 0, "C", false, 0, "")

		pdf.CellFormat(84*scale, 5*scale, "Target pada bulan", "1", 0, "C", false, 0, "")

		pdf.CellFormat(widths[14], headerH, "Jumlah", "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[15], headerH, "Pagu Anggaran", "1", 0, "C", false, 0, "")
		pdf.CellFormat(widths[16], headerH, "Keterangan", "1", 0, "C", false, 0, "")

		pdf.SetXY(x0+50*scale, y0+5*scale)

		for i := 1; i <= 12; i++ {
			pdf.CellFormat(
				7*scale, 7*scale, itoa(i),
				"1", 0, "C", false, 0, "",
			)
		}

		pdf.SetXY(x0, y0+headerH)
		pdf.SetFont("Arial", "", 5.5*scale)
	}

	// Header pertama.
	ensurePageSpace(pdf, headerH+rowH)
	drawHeader()

	for i, r := range rows {
		_, pageH := pdf.GetPageSize()
		_, _, _, bottomMargin := pdf.GetMargins()

		if pdf.GetY()+rowH > pageH-bottomMargin {
			pdf.AddPage()
			drawHeader()
		}

		pdf.CellFormat(7*scale, rowH, itoa(i+1), "1", 0, "C", false, 0, "")
		pdf.CellFormat(43*scale, rowH, r.name, "1", 0, "L", false, 0, "")

		for _, m := range r.months {
			pdf.CellFormat(7*scale, rowH, m, "1", 0, "C", false, 0, "")
		}

		pdf.CellFormat(10*scale, rowH, r.total, "1", 0, "C", false, 0, "")
		pdf.CellFormat(22*scale, rowH, r.budget, "1", 0, "C", false, 0, "")
		pdf.CellFormat(14*scale, rowH, r.note, "1", 1, "C", false, 0, "")
	}

	// Baris total.
	_, pageH := pdf.GetPageSize()
	_, _, _, bottomMargin := pdf.GetMargins()

	if pdf.GetY()+totalH > pageH-bottomMargin {
		pdf.AddPage()
		drawHeader()
	}

	pdf.SetFont("Arial", "B", 6*scale)
	pdf.CellFormat(
		(7+43+84)*scale, totalH, totalLabel,
		"1", 0, "L", false, 0, "",
	)
	pdf.CellFormat(10*scale, totalH, total, "1", 0, "C", false, 0, "")
	pdf.CellFormat(22*scale, totalH, budget, "1", 0, "C", false, 0, "")
	pdf.CellFormat(14*scale, totalH, "", "1", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "", 9)
}

type proposalRow struct {
	no, kind, proposal, issue, note string
}

func drawProposalTable(pdf *fpdf.Fpdf, rows []proposalRow) {
	widths := []float64{8, 24, 38, 64, 46}

	pageW, _ := pdf.GetPageSize()
	scale := pageW / 210.0

	for i := range widths {
		widths[i] *= scale
	}

	headers := []string{
		"No",
		"Jenis Usulan",
		"Usulan",
		"Permasalahan / Uraian",
		"Keterangan",
	}

	headerH := 8 * scale
	lineH := 3 * scale

	x0 := pdf.GetX()

	drawHeader := func() {
		pdf.SetFont("Arial", "B", 6*scale)
		pdf.SetXY(x0, pdf.GetY())

		for i, h := range headers {
			pdf.CellFormat(
				widths[i], headerH, h,
				"1", 0, "C", false, 0, "",
			)
		}

		pdf.Ln(-1)
		pdf.SetFont("Arial", "", 6*scale)
	}

	ensurePageSpace(pdf, headerH+18*scale)
	drawHeader()

	for _, r := range rows {
		values := []string{
			r.no,
			r.kind,
			r.proposal,
			r.issue,
			r.note,
		}

		maxLines := 1

		for i, value := range values {
			lines := pdf.SplitText(value, widths[i]-2*scale)
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
		}

		h := 18 * scale
		contentH := float64(maxLines)*lineH + 2*scale

		if contentH > h {
			h = contentH
		}

		_, pageH := pdf.GetPageSize()
		_, _, _, bottomMargin := pdf.GetMargins()

		if pdf.GetY()+h > pageH-bottomMargin {
			pdf.AddPage()
			drawHeader()
		}

		y0 := pdf.GetY()
		x := x0

		for i, value := range values {
			pdf.Rect(x, y0, widths[i], h, "D")

			pdf.SetXY(x+scale, y0+scale)
			pdf.MultiCell(
				widths[i]-2*scale,
				lineH,
				value,
				"",
				"C",
				false,
			)

			x += widths[i]
		}

		pdf.SetXY(x0, y0+h)
	}

	pdf.SetFont("Arial", "", 9)
}

func itoa(n int) string {
	digits := "0123456789"
	if n < 10 { return string(digits[n]) }
	return string(digits[n/10]) + string(digits[n%10])
}

func sum(values []float64) float64 {
	var total float64
	for _, v := range values { total += v }
	return total
}