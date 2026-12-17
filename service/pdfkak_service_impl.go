package service

import (
	"bytes"
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/repository"

	"github.com/go-pdf/fpdf"
)

type PdfKakServiceImpl struct {
	ReviewRepository       repository.ReviewRepository
	DB                     *sql.DB
	PohonKinerjaRepository repository.PohonKinerjaRepository
	pegawaiRepository      repository.PegawaiRepository
	opdRepository          repository.OpdRepository
}

func NewPdfKakServiceImpl(reviewRepository repository.ReviewRepository, db *sql.DB, pohonkinerjaRepository repository.PohonKinerjaRepository, pegawaiRepository repository.PegawaiRepository, opdRepository repository.OpdRepository) *PdfKakServiceImpl {
	return &PdfKakServiceImpl{
		ReviewRepository:       reviewRepository,
		DB:                     db,
		PohonKinerjaRepository: pohonkinerjaRepository,
		pegawaiRepository:      pegawaiRepository,
		opdRepository:          opdRepository,
	}
}

func (service *PdfKakServiceImpl) CetakPDFKak(ctx context.Context) ([]byte, error) {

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
	pdf.CellFormat(0, 6, "KELUARAN (OUTPUT) KEGIATAN TA 2023_perubahan", "", 1, "C", false, 0, "")
	pdf.Ln(8)

	identity := [][2]string{
		{"Perangkat Daerah", "Badan Perencanaan, Penelitian dan Pengembangan Daerah"},
		{"Program", "PROGRAM PENUNJANG URUSAN PEMERINTAHAN DAERAH KABUPATEN/KOTA"},
		{"Indikator Kinerja Program", "Nilai SAKIP"},
		{"Target", "80,01"},
		{"Satuan", "Skor"},
		{"Kegiatan", "Perencanaan, Penganggaran, dan Evaluasi Kinerja Perangkat Daerah"},
		{"Indikator Kinerja Kegiatan (Output)", "Nilai Indeks Reformasi Birokrasi Perangkat Daerah"},
		{"Target", "100"},
		{"Satuan", "prosentase"},
		{"Sub Kegiatan", "Evaluasi Kinerja Perangkat Daerah"},
		{"Indikator Kinerja Sub Kegiatan (Output)", "jumlah dokumen evaluasi perangkat daerah"},
		{"Target", "2"},
		{"Satuan", "Dokumen"},
		{"Jumlah Sasaran/Rencana Kinerja", "2"},
		{"Pagu Anggaran", "Rp. 108,944,000.0"},
	}
	for _, v := range identity {
		labelValue(pdf, v[0], v[1], 5.5)
	}
	pdf.Ln(5)

	sectionTitle(pdf, "1.", "Tersusunnya dokumen Laporan Kinerja Perangkat Daerah")
	kakLabelValue(pdf, "Indikator Kinerja (Output)", "Jumlah dokumen", 5, 9)
	kakLabelValue(pdf, "Target", "2", 5, 9)
	kakLabelValue(pdf, "Satuan", "dokumen", 5, 9)
	kakLabelValue(pdf, "a. Dasar Hukum", "Peraturan Menteri Dalam Negeri Nomor 86 Tahun 2017", 5, 9)
	kakLabelValue(pdf, "b. Gambaran Umum", "Penyusunan dokumen laporan kinerja disusun setiap akhir tahun. Dokumen tersebut terdiri dari data dan informasi kinerja mulai dari capaian kinerja tujuan, sasaran, program, kegiatan, sub kegiatan beserta pagu anggaran. Dokumen tersebut adalah LKj dan LKPj.", 5, 9)
	kakLabelValue(pdf, "c. Penerima Manfaat", "BAPPPEDA", 5, 9)
	kakLabelValue(pdf, "d. Data Terpilah", "jumlah ASN 29 orang", 5, 9)
	kakLabelValue(pdf, "e. Permasalahan", "pengumpulan data kinerja memerlukan waktu yang cepat, sedangkan pemroduksi data yaitu pejabat banyak pekerjaan, sehingga sering terjadi keterlambatan pengumpulan data\n\nPenyebab\n\n1. Internal\n\njumlah ASN yang semakin berkurang\n\n2. External\n\npermintaan data yang akurat dan cepat", 5, 9)
	kakLabelValue(pdf, "f. Resiko", "data capaian kinerja tidak tersedia tepat waktu", 5, 9)

	// ---------------- HALAMAN 2 ----------------
	pdf.AddPage()
	sectionTitle(pdf, "g.", "Rencana Aksi dan Anggaran")
	drawActionTable(pdf, []actionRow{
		{"Rapat Koordinasi Internal", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "10", "-", "-"}, "10", "Rp. 3,680,000.0", "-"},
		{"Pengumpulan data kinerja", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "10", "10", "-"}, "20", "Rp. 0", "-"},
		{"verifikasi data kinerja", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "-", "10", "-"}, "10", "Rp. 2,600,000.0", "-"},
		{"pnyusunan pelaporan data capaian kinerja", [12]string{"-", "-", "-", "-", "-", "-", "-", "-", "-", "-", "-", "60"}, "60", "Rp. 0", "-"},
	}, "Total sasaran ini adalah 3 bulan", "100", "Rp. 6,280,000.0")

	pdf.Ln(5)
	sectionTitle(pdf, "h.", "Usulan yang terakomodir")
	drawProposalTable(pdf, []proposalRow{
		{"1", "Mandatori", "Penyusunan dokumen laporan evaluasi Pembangunan Perangkat Daerah", "", "Permendagri Nomor 86 Tahun 2017"},
		{"2", "Mandatori", "Penyusunan dokumen laporan evaluasi Pembangunan Perangkat Daerah", "", "Permendagri Nomor 86 Tahun 2017"},
	})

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
	pdf.AddPage()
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

    err := pdf.Output(&buffer)
    if err != nil {
        return nil, err
    }

    return buffer.Bytes(), nil
	
}


func kakLabelValue(
	pdf *fpdf.Fpdf,
	label, value string,
	lineH, fontSize float64,
) {
	x := pdf.GetX()
	y := pdf.GetY()

	pageW, _ := pdf.GetPageSize()

	// Lebar kolom
	labelW := 47.0
	colonW := 5.0
	valueW := pageW - 30 - labelW - colonW

	pdf.SetFont("Arial", "", fontSize)

	// Hitung tinggi berdasarkan isi terpanjang
	labelLines := pdf.SplitText(label, labelW)
	valueLines := pdf.SplitText(value, valueW)

	maxLines := len(labelLines)
	if len(valueLines) > maxLines {
		maxLines = len(valueLines)
	}

	if maxLines < 1 {
		maxLines = 1
	}

	rowH := float64(maxLines) * lineH

	// Kolom 1: Label
	pdf.SetXY(x, y)
	pdf.MultiCell(
		labelW,
		lineH,
		label,
		"",
		"L",
		false,
	)

	// Kolom 2: Titik dua
	pdf.SetXY(x+labelW, y)
	pdf.CellFormat(
		colonW,
		lineH,
		":",
		"",
		0,
		"L",
		false,
		0,
		"",
	)

	// Kolom 3: Isi
	pdf.SetXY(x+labelW+colonW, y)
	pdf.MultiCell(
		valueW,
		lineH,
		value,
		"",
		"L",
		false,
	)

	// Pindah ke baris berikutnya
	pdf.SetXY(x, y+rowH+1)
}


func labelValue(pdf *fpdf.Fpdf, label, value string, lineH float64) {
	x := pdf.GetX()
	y := pdf.GetY()
	labelW := 47.0
	valueX := x + labelW + 3
	pdf.SetFont("Arial", "", 9)
	pdf.SetXY(x, y)
	pdf.MultiCell(labelW, lineH, label, "", "L", false)
	labelEndY := pdf.GetY()
	pdf.SetXY(valueX, y)
	pdf.MultiCell(180-labelW-3, lineH, ":  "+value, "", "L", false)
	valueEndY := pdf.GetY()
	if labelEndY > valueEndY {
		valueEndY = labelEndY
	}
	pdf.SetXY(x, valueEndY+1)
}

func sectionTitle(pdf *fpdf.Fpdf, number, title string) {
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

func drawActionTable(pdf *fpdf.Fpdf, rows []actionRow, totalLabel, total, budget string) {
	// Lebar total 180 mm: No 7, tahapan 43, bulan 12x7, jumlah 10, pagu 22, ket 14.
	widths := []float64{7, 43}
	for i := 0; i < 12; i++ { widths = append(widths, 7) }
	widths = append(widths, 10, 22, 14)
	pageW, _ := pdf.GetPageSize()
	scale := pageW / 210.0
	for i := range widths { widths[i] *= scale }
	x0 := pdf.GetX()
	y0 := pdf.GetY()
	pdf.SetFont("Arial", "B", 6*scale)
	pdf.CellFormat(widths[0], 12, "No", "1", 0, "C", false, 0, "")
	pdf.CellFormat(widths[1], 12, "Tahapan Kerja", "1", 0, "C", false, 0, "")
	monthW := 84.0 * scale
	pdf.CellFormat(monthW, 5, "Target pada bulan", "1", 0, "C", false, 0, "")
	pdf.CellFormat(widths[14], 12, "Jumlah", "1", 0, "C", false, 0, "")
	pdf.CellFormat(widths[15], 12, "Pagu Anggaran", "1", 0, "C", false, 0, "")
	pdf.CellFormat(widths[16], 12, "Keterangan", "1", 1, "C", false, 0, "")
	pdf.SetXY(x0+7*scale+43*scale, y0+5*scale)
	for i := 1; i <= 12; i++ { pdf.CellFormat(7*scale, 7*scale, itoa(i), "1", 0, "C", false, 0, "") }
	pdf.SetXY(x0, y0+12*scale)
	pdf.SetFont("Arial", "", 5.5*scale)
	for i, r := range rows {
		pdf.CellFormat(7*scale, 9*scale, itoa(i+1), "1", 0, "C", false, 0, "")
		pdf.CellFormat(43*scale, 9*scale, r.name, "1", 0, "L", false, 0, "")
		for _, m := range r.months { pdf.CellFormat(7*scale, 9*scale, m, "1", 0, "C", false, 0, "") }
		pdf.CellFormat(10*scale, 9*scale, r.total, "1", 0, "C", false, 0, "")
		pdf.CellFormat(22*scale, 9*scale, r.budget, "1", 0, "C", false, 0, "")
		pdf.CellFormat(14*scale, 9*scale, r.note, "1", 1, "C", false, 0, "")
	}
	pdf.SetFont("Arial", "B", 6*scale)
	pdf.CellFormat((7+43+84)*scale, 8*scale, totalLabel, "1", 0, "L", false, 0, "")
	pdf.CellFormat(10*scale, 8*scale, total, "1", 0, "C", false, 0, "")
	pdf.CellFormat(22*scale, 8*scale, budget, "1", 0, "C", false, 0, "")
	pdf.CellFormat(14*scale, 8*scale, "", "1", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "", 9)
}

type proposalRow struct {
	no, kind, proposal, issue, note string
}

func drawProposalTable(pdf *fpdf.Fpdf, rows []proposalRow) {
	widths := []float64{8, 24, 38, 64, 46}
	pageW, _ := pdf.GetPageSize()
	scale := pageW / 210.0
	for i := range widths { widths[i] *= scale }
	pdf.SetFont("Arial", "B", 6*scale)
	headers := []string{"No", "Jenis Usulan", "Usulan", "Permasalahan / Uraian", "Keterangan"}
	for i, h := range headers { pdf.CellFormat(widths[i], 8, h, "1", 0, "C", false, 0, "") }
	pdf.Ln(-1)
	pdf.SetFont("Arial", "", 6*scale)
	for _, r := range rows {
		values := []string{r.no, r.kind, r.proposal, r.issue, r.note}
		// Baris memakai tinggi tetap agar kolom sejajar seperti tabel pada referensi.
		h := 18.0 * scale
		for i, v := range values {
			x, y := pdf.GetXY()
			pdf.Rect(x, y, widths[i], h, "D")
			pdf.SetXY(x+1, y+1)
			pdf.MultiCell(widths[i]-2*scale, 3*scale, v, "", "C", false)
			pdf.SetXY(x+widths[i], y)
		}
		pdf.SetXY(pdf.GetX()-sum(widths), pdf.GetY()+h)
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