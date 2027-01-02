package app

import (
	"ekak_kabupaten_madiun/controller"
	"net/http"

	_ "ekak_kabupaten_madiun/docs"

	"github.com/julienschmidt/httprouter"
	httpSwagger "github.com/swaggo/http-swagger"
)

type RouteController struct {
}

func NewRouter(
	rencanaKinerjaController controller.RencanaKinerjaController,
	rencanaAksiController controller.RencanaAksiController,
	pelaksanaanRencanaAksiController controller.PelaksanaanRencanaAksiController,
	usulanMusrebangController controller.UsulanMusrebangController,
	usulanMandatoriController controller.UsulanMandatoriController,
	usulanPokokPikiranController controller.UsulanPokokPikiranController,
	usulanInisiatifController controller.UsulanInisiatifController,
	usulanTerpilihController controller.UsulanTerpilihController,
	gambaranUmumController controller.GambaranUmumController,
	dasarHukumController controller.DasarHukumController,
	inovasiController controller.InovasiController,
	subKegiatanController controller.SubKegiatanController,
	subKegiatanTerpilihController controller.SubKegiatanTerpilihController,
	pohonKinerjaOpdController controller.PohonKinerjaOpdController,
	pegawaiController controller.PegawaiController,
	lembagaController controller.LembagaController,
	jabatanController controller.JabatanController,
	pohonKinerjaAdminController controller.PohonKinerjaAdminController,
	opdController controller.OpdController,
	programController controller.ProgramController,
	urusanController controller.UrusanController,
	bidangUrusanController controller.BidangUrusanController,
	kegiatanController controller.KegiatanController,
	userController controller.UserController,
	roleController controller.RoleController,
	tujuanOpdController controller.TujuanOpdController,
	crosscuttingOpdController controller.CrosscuttingOpdController,
	manualIKController controller.ManualIKController,
	reviewController controller.ReviewController,
	periodeController controller.PeriodeController,
	tujuanPemdaController controller.TujuanPemdaController,
	sasaranPemdaController controller.SasaranPemdaController,
	permasalahanRekinController controller.PermasalahanRekinController,
	ikuController controller.IkuController,
	sasaranOpdController controller.SasaranOpdController,
	visiPemdaController controller.VisiPemdaController,
	misiPemdaController controller.MisiPemdaController,
	matrixRenstraController controller.MatrixRenstraController,
	cascadingOpdController controller.CascadingOpdController,
	rincianBelanjaController controller.RincianBelanjaController,
	kelompokAnggaranController controller.KelompokAnggaranController,
	csfController controller.CSFController,
	programUnggulanController controller.ProgramUnggulanController,
	programPrioritasPusatController controller.ProgramPrioritasPusatController,
	matrixRenjaController controller.MatrixRenjaController,
	targetProgramKegiatanController controller.TargetProgramKegiatanController,
	dataMasterController controller.DataMasterController,
	pkController controller.PkController,
	rencanaAksiOpdController controller.RencanaAksiOpdController,
	lockRenaksiOpdController controller.LockRenaksiOpdController,
	strategicArahKebijakanController controller.StrategicArahKebijakanPemdaController,
	indikatorController controller.IndikatorController,
	ikkController controller.IkkController,
	ikdController controller.IkdController,
	isuGlobalController controller.IsuGlobalController,
	isuKlhsController controller.IsuKlhsController,
	isuNasionalController controller.IsuNasionalController,
	isuRegionalController controller.IsuRegionalController,
	ppdController controller.PpdController,
	nspkController controller.NspkController,
	nspkopdController controller.NspkOpdController,
	arahkebijakanController controller.ArahKebijakanController,
	pptkController controller.PptkController,
	jenisinovasiController controller.JenisInovasiController,
	inovasiRekinController controller.InovasiRekinController,
	outcomeMatrixController controller.OutcomeMatrixController,
	pdfkakController controller.PdfKakController,
) *httprouter.Router {
	router := httprouter.New()

	router.GET("/swagger/*any", func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		handler := httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
			httpSwagger.PersistAuthorization(true),
			httpSwagger.UIConfig(map[string]string{
				"docExpansion": "\"none\"",
				"filter":       "true",
			}),
		)
		handler.ServeHTTP(w, r)
	})
	//rencana_kinerja
	router.POST("/rencana_kinerja/create", rencanaKinerjaController.Create)
	router.GET("/get_rencana_kinerja/pegawai/:pegawai_id", rencanaKinerjaController.FindAllRencanaKinerja)
	router.GET("/detail-rencana_kinerja/:rencana_kinerja_id", rencanaKinerjaController.FindById)
	router.PUT("/rencana_kinerja/update/:id", rencanaKinerjaController.Update)
	router.DELETE("/rencana_kinerja/delete/:id", rencanaKinerjaController.Delete)
	router.GET("/rencana_kinerja_pokin/pokin_by_pelaksana/:pegawai_id/:tahun", pohonKinerjaOpdController.FindPokinByPelaksana)
	router.POST("/rencana_kinerja/create_level1", rencanaKinerjaController.CreateRekinLevel1)
	// router.PUT("/rencana_kinerja/update_level1/:id", rencanaKinerjaController.UpdateRekinLevel1)
	router.GET("/rencana_kinerja_level1/:id", rencanaKinerjaController.FindIdRekinLevel1)
	router.GET("/rencanakinerja/pegawai_level_1/:pegawai_id/:kode_opd/:tahun", rencanaKinerjaController.FindAllRekinLevel1)
	router.GET("/rencana_kinerja_level3/:kode_opd/:tahun", rencanaKinerjaController.FindRekinLevel3)
	router.GET("/rencana_kinerja_opd/findall", rencanaKinerjaController.FindAll)
	// router.GET("/rencana_kinerja_sasaran_opd/pegawai_level1/:pegawai_id/tahun/:tahun", rencanaKinerjaController.FindRekinSasaranOpd)
	router.GET("/rencana_kinerja_level3_by_pokin_atasan/:pokinid/:kode_opd/:tahun", rencanaKinerjaController.FindRekinLevel3ByPokinAtasan)

	//rencana_aksi
	router.GET("/rencana_aksi/findall/:rencana_kinerja_id", rencanaAksiController.FindAll)
	router.GET("/rencana_aksi/rekin/:rencana_kinerja_id", rencanaAksiController.FindByRekin)
	router.GET("/rencana_aksi/pegawai/:nip/:kode_opd/:tahun", rencanaAksiController.FindByPegawai)
	// router.GET("/rencana_kinerja/:rekin_id/rincian_kak", rencanaAksiController.FindAll)
	router.GET("/detail-rencana_aksi/:rencanaaksiId", rencanaAksiController.FindById)
	router.POST("/rencana_aksi/create/rencanaaksi/:rekin_id", rencanaAksiController.Create)
	router.PUT("/rencana_aksi/update/rencanaaksi/:rencanaaksiId", rencanaAksiController.Update)
	router.DELETE("/rencana_aksi/delete/rencanaaksi/:rencanaaksiId", rencanaAksiController.Delete)

	//pelaksanaan_rencana_aksi
	router.POST("/pelaksanaan_rencana_aksi/create/:rencanaAksiId", pelaksanaanRencanaAksiController.Create)
	router.PUT("/pelaksanaan_rencana_aksi/update/:pelaksanaanRencanaAksiId", pelaksanaanRencanaAksiController.Update)
	router.GET("/pelaksanaan_rencana_aksi/detail/:id", pelaksanaanRencanaAksiController.FindById)
	router.DELETE("/pelaksanaan_rencana_aksi/delete/:id", pelaksanaanRencanaAksiController.Delete)
	router.POST("/pelaksanaan_rencana_aksi/create_rata/:rencanaAksiId", pelaksanaanRencanaAksiController.CreateRata)

	//usulan musrebang
	router.POST("/usulan_musrebang/create", usulanMusrebangController.Create)
	router.PUT("/usulan_musrebang/update/:id", usulanMusrebangController.Update)
	router.PUT("/usulan_musrebang/update/:id/:pegawai_id", usulanMusrebangController.Update)
	router.GET("/usulan_musrebang/detail/:id", usulanMusrebangController.FindById)
	router.DELETE("/usulan_musrebang/delete/:id", usulanMusrebangController.Delete)
	router.GET("/usulan_musrebang/pilihan", usulanMusrebangController.FindAll)
	router.GET("/usulan_musrebang/findall", usulanMusrebangController.FindAll)
	router.GET("/usulan_musrebang/opd/:kode_opd", usulanMusrebangController.FindAll)
	router.POST("/usulan_musrebang/create_rekin/:rencana_kinerja_id", usulanMusrebangController.CreateRekin)
	router.DELETE("/usulan_musrebang/delete_usulan_terpilih/:id", usulanMusrebangController.DeleteUsulanTerpilih)

	//usulan mandatori
	router.POST("/usulan_mandatori/create", usulanMandatoriController.Create)
	router.POST("/usulan_mandatori/create/:pegawai_id", usulanMandatoriController.Create)
	router.PUT("/usulan_mandatori/update/:id", usulanMandatoriController.Update)
	router.PUT("/usulan_mandatori/update/:id/:pegawai_id", usulanMandatoriController.Update)
	router.GET("/usulan_mandatori/detail/:id", usulanMandatoriController.FindById)
	router.DELETE("/usulan_mandatori/delete/:id", usulanMandatoriController.Delete)
	router.GET("/usulan_mandatori/findall", usulanMandatoriController.FindAll)
	router.GET("/usulan_mandatori/pilihan", usulanMandatoriController.FindAll)
	router.GET("/usulan_mandatori/pegawai/:pegawai_id", usulanMandatoriController.FindAll)

	//usulan pokok pikiran
	router.POST("/usulan_pokok_pikiran/create", usulanPokokPikiranController.Create)
	router.POST("/usulan_pokok_pikiran/create/:pegawai_id", usulanPokokPikiranController.Create)
	router.PUT("/usulan_pokok_pikiran/update/:id", usulanPokokPikiranController.Update)
	router.PUT("/usulan_pokok_pikiran/update/:id/:pegawai_id", usulanPokokPikiranController.Update)
	router.GET("/usulan_pokok_pikiran/detail/:id", usulanPokokPikiranController.FindById)
	router.DELETE("/usulan_pokok_pikiran/delete/:id", usulanPokokPikiranController.Delete)
	router.GET("/usulan_pokok_pikiran/findall", usulanPokokPikiranController.FindAll)
	router.GET("/usulan_pokok_pikiran/pilihan", usulanPokokPikiranController.FindAll)
	router.GET("/usulan_pokok_pikiran/opd/:kode_opd", usulanPokokPikiranController.FindAll)
	router.POST("/usulan_pokok_pikiran/create_rekin/:rencana_kinerja_id", usulanPokokPikiranController.CreateRekin)
	router.DELETE("/usulan_pokok_pikiran/delete_usulan_terpilih/:id", usulanPokokPikiranController.DeleteUsulanTerpilih)

	//usulan inisiatif
	router.POST("/usulan_inisiatif/create", usulanInisiatifController.Create)
	router.POST("/usulan_inisiatif/create/:pegawai_id", usulanInisiatifController.Create)
	router.PUT("/usulan_inisiatif/update/:id", usulanInisiatifController.Update)
	router.PUT("/usulan_inisiatif/update/:id/:pegawai_id", usulanInisiatifController.Update)
	router.GET("/usulan_inisiatif/detail/:id", usulanInisiatifController.FindById)
	router.DELETE("/usulan_inisiatif/delete/:id", usulanInisiatifController.Delete)
	router.GET("/usulan_inisiatif/findall", usulanInisiatifController.FindAll)
	router.GET("/usulan_inisiatif/pilihan", usulanInisiatifController.FindAll)
	router.GET("/usulan_inisiatif/pegawai/:pegawai_id", usulanInisiatifController.FindAll)

	//gambaran umum
	router.POST("/gambaran_umum/create/:rencana_kinerja_id", gambaranUmumController.Create)
	router.GET("/gambaran_umum/findall/:rencana_kinerja_id", gambaranUmumController.FindAll)
	router.GET("/gambaran_umum/detail/:id", gambaranUmumController.FindById)
	router.PUT("/gambaran_umum/update/:id", gambaranUmumController.Update)
	router.DELETE("/gambaran_umum/delete/:id", gambaranUmumController.Delete)

	//inovasi rekin
	router.POST("/inovasi_rekin/create/:rencana_kinerja_id", inovasiRekinController.Create)
	router.GET("/inovasi_rekin/findall/:rencana_kinerja_id", inovasiRekinController.FindAll)
	router.GET("/inovasi_rekin/detail/:id", inovasiRekinController.FindById)
	router.PUT("/inovasi_rekin/update/:id", inovasiRekinController.Update)
	router.DELETE("/inovasi_rekin/delete/:id", inovasiRekinController.Delete)

	//laporan inovasi
	router.GET("/laporan-inovasi/findall/:kode_opd/:tahun", inovasiRekinController.FindAllKodeOpdTahun)

	//dasar hukum
	router.POST("/dasar_hukum/create/:rencana_kinerja_id", dasarHukumController.Create)
	router.GET("/dasar_hukum/findall/:rencana_kinerja_id", dasarHukumController.FindAll)
	router.GET("/dasar_hukum/detail/:id", dasarHukumController.FindById)
	router.PUT("/dasar_hukum/update/:id", dasarHukumController.Update)
	router.DELETE("/dasar_hukum/delete/:id", dasarHukumController.Delete)

	//inovasi
	router.POST("/inovasi/create/:rencana_kinerja_id", inovasiController.Create)
	router.GET("/inovasi/findall/:rencana_kinerja_id", inovasiController.FindAll)
	router.GET("/inovasi/detail/:id", inovasiController.FindById)
	router.PUT("/inovasi/update/:id", inovasiController.Update)
	router.DELETE("/inovasi/delete/:id", inovasiController.Delete)

	//sub kegiatan
	router.POST("/sub_kegiatan/create", subKegiatanController.Create)
	router.PUT("/sub_kegiatan/update/:id", subKegiatanController.Update)
	router.GET("/sub_kegiatan/detail/:id", subKegiatanController.FindById)
	router.GET("/sub_kegiatan/findall", subKegiatanController.FindAll)
	router.GET("/sub_kegiatan/findall/v2", subKegiatanController.FindAllWithIndikator)
	router.GET("/sub_kegiatan/pilihan/:kode_opd", subKegiatanController.FindAll)
	router.GET("/sub_kegiatan/byrekinid/:rencana_kinerja_id", subKegiatanController.FindAll)
	router.DELETE("/sub_kegiatan/delete/:id", subKegiatanController.Delete)
	router.GET("/sub_kegiatan/kak/:kode_opd/:kode_subkegiatan/:tahun", subKegiatanController.FindSubKegiatanKAK)

	//sub kegiatan terpilih
	router.POST("/sub_kegiatan/create_rekin/:rencana_kinerja_id", subKegiatanTerpilihController.CreateRekin)
	router.DELETE("/sub_kegiatan/delete_subkegiatan_terpilih/:id", subKegiatanTerpilihController.DeleteSubKegiatanTerpilih)
	router.PUT("/subkegiatanterpilih/create/:rencana_kinerja_id", subKegiatanTerpilihController.Update)
	router.DELETE("/subkegiatanterpilih/delete/:rencana_kinerja_id/:kode_subkegiatan", subKegiatanTerpilihController.Delete)
	router.GET("/subkegiatanterpilih/findbykodesubkegiatan/:kode_subkegiatan", subKegiatanTerpilihController.FindByKodeSubKegiatan)

	//pohon kinerja opd
	router.POST("/pohon_kinerja_opd/create", pohonKinerjaOpdController.Create)
	router.PUT("/pohon_kinerja_opd/update/:id", pohonKinerjaOpdController.Update)
	router.GET("/pohon_kinerja_opd/detail/:id", pohonKinerjaOpdController.FindById)
	router.DELETE("/pohon_kinerja_opd/delete/:id", pohonKinerjaOpdController.Delete)
	router.GET("/pohon_kinerja_opd/findall/:kode_opd/:tahun", pohonKinerjaOpdController.FindAll)
	router.GET("/pohon_kinerja_opd/strategic_no_parent/:kode_opd/:tahun", pohonKinerjaOpdController.FindStrategicNoParent)
	router.DELETE("/pohon_kinerja_opd/delete_pelaksana/:id", pohonKinerjaOpdController.DeletePelaksana)
	router.DELETE("/pohon_kinerja_opd/delete_pokin_pemda/:id", pohonKinerjaOpdController.DeletePokinPemdaInOpd)
	router.PUT("/pohon_kinerja_opd/pindah_parent/:id", pohonKinerjaOpdController.UpdateParent)
	router.GET("/pohon_kinerja_opd/pokin_clone_pokin_opd_statistik/:kode_opd/:tahun/:level_pohon", pohonKinerjaOpdController.FindAllPokinParentClonePokinOpd)
	router.PUT("/pohon_kinerja_opd/update_parent_clone/:id", pohonKinerjaOpdController.UpdateParentClone)

	// strategic arah kebijakan opd
	router.GET("/strategi_arah_kebijakan_opd/:kode_opd/:tahun", pohonKinerjaOpdController.FindAllArah)
	router.GET("/export/strategi_arah_kebijakan_opd/:kode_opd/:tahun", pohonKinerjaOpdController.ExportExcel)

	// arah kebijakan opd
	router.POST("/arah-kebijakan/create", arahkebijakanController.Create)
	router.PUT("/arah-kebijakan/update/:id", arahkebijakanController.Update)

	// strategic arah kebijakan pemda
	router.GET("/strategi_arah_kebijakan_pemda/:tahun_awal/:tahun_akhir", strategicArahKebijakanController.FindAll)
	router.GET("/cari/:kode_opd/:tahun", strategicArahKebijakanController.FindIsu)
	router.GET("/export/strategi_arah_kebijakan_pemda/:tahun_awal/:tahun_akhir", strategicArahKebijakanController.ExportExcel)

	//pohon kinerja admin
	router.POST("/pohon_kinerja_admin/create", pohonKinerjaAdminController.Create)
	router.PUT("/pohon_kinerja_admin/update/:pohonKinerjaId", pohonKinerjaAdminController.Update)
	router.GET("/pohon_kinerja_admin/detail/:id", pohonKinerjaAdminController.FindById)
	router.DELETE("/pohon_kinerja_admin/delete/:pohonKinerjaId", pohonKinerjaAdminController.Delete)
	router.GET("/pohon_kinerja_admin/findall/:tahun", pohonKinerjaAdminController.FindAll)
	router.GET("/pohon_kinerja_admin/tematik/:idPokin", pohonKinerjaAdminController.FindPokinAdminByIdHierarki)
	router.POST("/pohon_kinerja_admin/clone_strategic/create", pohonKinerjaAdminController.CreateStrategicAdmin)
	router.POST("/pohon_kinerja_admin/clone_pokin_pemda/create", pohonKinerjaAdminController.CloneStrategiFromPemda)
	router.PUT("/pohon_kinerja_admin/tolak_pokin/:pohonKinerjaId", pohonKinerjaAdminController.UpdatePokinStatusTolak)
	router.GET("/pohon_kinerja_admin/crosscutting/:kode_opd/:tahun", pohonKinerjaAdminController.FindPokinByCrosscuttingStatus)
	router.POST("/pokin/activation_tematik/:id", pohonKinerjaAdminController.AktiforNonAktifTematik)
	router.GET("/pokin_tematik/list_opd/:tahun", pohonKinerjaAdminController.FindListOpdAllTematik)
	router.POST("/clone_pokin_pemda/:id", pohonKinerjaAdminController.ClonePokinPemda)
	// router.POST("/pohon_kinerja_admin/crosscutting/create", pohonKinerjaAdminController.CrosscuttingOpd)
	// router.PUT("/pohon_kinerja_admin/setujui_crosscutting/:pohonKinerjaId", pohonKinerjaAdminController.SetujuiCrosscutting)
	// router.PUT("/pohon_kinerja_admin/tolak_crosscutting/:pohonKinerjaId", pohonKinerjaAdminController.TolakCrosscutting)

	//pohon kinerja for dropdown
	router.GET("/pohon_kinerja/tematik/:tahun", pohonKinerjaAdminController.FindPokinByTematik)
	router.GET("/pohon_kinerja/strategic/:kode_opd/:tahun", pohonKinerjaAdminController.FindPokinByStrategic)
	router.GET("/pohon_kinerja/tactical/:kode_opd/:tahun", pohonKinerjaAdminController.FindPokinByTactical)
	router.GET("/pohon_kinerja/operational/:kode_opd/:tahun", pohonKinerjaAdminController.FindPokinByOperational)
	router.GET("/pohon_kinerja/status/:kode_opd/:tahun", pohonKinerjaAdminController.FindPokinByStatus)
	router.GET("/pohon_kinerja/pemda/:kode_opd/:tahun", pohonKinerjaAdminController.FindPokinFromPemda)
	router.GET("/pohon_kinerja/pilih_parent/:kode_opd/:tahun/:level_pohon", pohonKinerjaAdminController.FindPokinFromOpd)
	router.GET("/pohon_kinerja_opd/pokinpemda_review/:id", pohonKinerjaOpdController.FindidPokinWithAllTema)
	router.GET("/pohon_kinerja/cetak/:id", pohonKinerjaAdminController.CetakPokin)

	// isustrategis - csf
	router.GET("/isustrategis/csfs/:tahun", csfController.AllCsfsByTahun)
	router.GET("/isustrategis/csf/detail/:id", csfController.FindById)

	//DATA MASTER
	//pegawai
	router.POST("/pegawai/create", pegawaiController.Create)
	router.PUT("/pegawai/update/:id", pegawaiController.Update)
	router.GET("/pegawai/detail/:id", pegawaiController.FindById)
	router.DELETE("/pegawai/delete/:id", pegawaiController.Delete)
	router.GET("/pegawai/findall", pegawaiController.FindAll)
	router.POST("/pegawai/tambahJabatan", pegawaiController.TambahJabatanPegawai)
	router.GET("/pegawai_by_level/:kode_opd/:level", pegawaiController.PegawaiOpdByLevel)

	//lembaga
	router.POST("/lembaga/create", lembagaController.Create)
	router.PUT("/lembaga/update/:id", lembagaController.Update)
	router.GET("/lembaga/detail/:id", lembagaController.FindById)
	router.DELETE("/lembaga/delete/:id", lembagaController.Delete)
	router.GET("/lembaga/findall", lembagaController.FindAll)

	//jabatan
	router.POST("/jabatan/create", jabatanController.Create)
	router.PUT("/jabatan/update/:id", jabatanController.Update)
	router.GET("/jabatan/detail/:id", jabatanController.FindById)
	router.DELETE("/jabatan/delete/:id", jabatanController.Delete)
	router.GET("/jabatan/findall/:kode_opd", jabatanController.FindAll)
	router.GET("/jabatan/findall/:kode_opd/:tahun", jabatanController.FindAll)

	//opd
	router.POST("/opd/create", opdController.Create)
	router.PUT("/opd/update/:opdId", opdController.Update)
	router.GET("/opd/detail/:opdId", opdController.FindById)
	router.DELETE("/opd/delete/:opdId", opdController.Delete)
	router.GET("/opd/findall", opdController.FindAll)

	//program
	router.POST("/program_kegiatan/create", programController.Create)
	router.PUT("/program_kegiatan/update/:programId", programController.Update)
	router.GET("/program_kegiatan/detail/:id", programController.FindById)
	router.DELETE("/program_kegiatan/delete/:id", programController.Delete)
	router.GET("/program_kegiatan/findall", programController.FindAll)
	router.GET("/program_kegiatan/findall/v2", programController.FindAllWithIndikator)
	// upsert indikator (create + update + delete dalam 1 request)
	router.PUT("/program_kegiatan/indikator/:program_id", programController.UpsertIndikator)

	//urusan
	router.POST("/urusan/create", urusanController.Create)
	router.PUT("/urusan/update/:id", urusanController.Update)
	router.GET("/urusan/detail/:id", urusanController.FindById)
	router.DELETE("/urusan/delete/:id", urusanController.Delete)
	router.GET("/urusan/findall", urusanController.FindAll)
	// router.GET("/urusan/findall/:kode_opd", urusanController.FindByKodeOpd)
	router.GET("/urusan/findall/:kode_opd/urusan_bidang", urusanController.FindUrusanAndBidangByKodeOpd)

	//bidang urusan
	router.POST("/bidang_urusan/create", bidangUrusanController.Create)
	router.PUT("/bidang_urusan/update/:id", bidangUrusanController.Update)
	router.GET("/bidang_urusan/detail/:id", bidangUrusanController.FindById)
	router.DELETE("/bidang_urusan/delete/:id", bidangUrusanController.Delete)
	router.GET("/bidang_urusan/findall", bidangUrusanController.FindAll)
	router.GET("/bidang_urusan/findall/:kode_opd", bidangUrusanController.FindByKodeOpd)

	//kegiatan
	router.POST("/kegiatan/create", kegiatanController.Create)
	router.PUT("/kegiatan/update/:id", kegiatanController.Update)
	router.GET("/kegiatan/detail/:id", kegiatanController.FindById)
	router.DELETE("/kegiatan/delete/:id", kegiatanController.Delete)
	router.GET("/kegiatan/findall", kegiatanController.FindAll)
	router.GET("/kegiatan/findall/v2", kegiatanController.FindAllWithIndikator)

	//rincian kak
	router.GET("/rencana_kinerja/:rencana_kinerja_id/pegawai/:pegawai_id/input_rincian_kak", rencanaKinerjaController.FindAllRincianKak)

	//role
	router.POST("/role/create", roleController.Create)
	router.PUT("/role/update/:id", roleController.Update)
	router.GET("/role/detail/:id", roleController.FindById)
	router.DELETE("/role/delete/:id", roleController.Delete)
	router.GET("/role/findall", roleController.FindAll)
	router.GET("/role/laporan_by_opd", roleController.LaporanRoleByOpd)

	//user
	router.POST("/user/create", userController.Create)
	router.PUT("/user/update/:id", userController.Update)
	router.GET("/user/detail/:id", userController.FindById)
	router.DELETE("/user/delete/:id", userController.Delete)
	router.GET("/user/findall", userController.FindAll)
	router.POST("/user/login", userController.Login)
	router.GET("/user/findbykodeopdandrole", userController.FindByKodeOpdAndRole)
	router.GET("/user/findpegawai/:nip", userController.FindByNip)
	// user info
	// user password checker
	router.GET("/user/info", userController.UserInfo)
	// update password
	router.PUT("/user/password", userController.UpdatePassword)

	//tujuan opd renstra
	router.POST("/tujuan_opd/renstra/create", tujuanOpdController.CreateTujuanOpdRenstra)
	router.PUT("/tujuan_opd/renstra/update/:tujuanOpdId", tujuanOpdController.UpdateTujuanOpdRenstra)
	router.GET("/tujuan_opd/detail/:tujuanOpdId", tujuanOpdController.FindById)
	router.DELETE("/tujuan_opd/delete/:tujuanOpdId", tujuanOpdController.Delete)
	router.GET("/tujuan_opd/findall/:kode_opd/tahunawal/:tahun_awal/tahunakhir/:tahun_akhir/jenisperiode/:jenis_periode", tujuanOpdController.FindAll)
	router.GET("/tujuan_opd/findall_only_name/:kode_opd/tahunawal/:tahun_awal/tahunakhir/:tahun_akhir/jenisperiode/:jenis_periode", tujuanOpdController.FindTujuanOpdOnlyName)
	router.GET("/tujuan_opd/renja/:kode_opd/:tahun/:jenis_periode", tujuanOpdController.FindTujuanOpdByTahun)

	//crosscutting opd
	router.POST("/crosscutting_opd/create/:parentId", crosscuttingOpdController.Create)
	router.PUT("/crosscutting_opd/update/:crosscuttingId", crosscuttingOpdController.Update)
	router.DELETE("/crosscutting_opd/delete/:crosscuttingId/:nip_pegawai", crosscuttingOpdController.Delete)
	router.GET("/crosscutting_opd/findall/:parentId", crosscuttingOpdController.FindAll)
	router.GET("/laporan/crosscutting/findall/:kode_opd/:tahun", crosscuttingOpdController.FindAllLaporanCrosscutting)
	router.GET("/cetak/laporan/crosscutting/:kode_opd/:tahun/download-pdf", crosscuttingOpdController.CetakLaporanCrosscutting)
	// INI SAJA
	router.POST("/crosscutting/:crosscuttingId/permission", crosscuttingOpdController.ApproveOrReject)
	router.DELETE("/crosscutting/:crosscuttingId/unused", crosscuttingOpdController.DeleteUnused)
	router.GET("/crosscutting_menunggu/:kode_opd/:tahun", crosscuttingOpdController.FindPokinByCrosscuttingStatus)
	router.GET("/crosscutting_opd/opd-from/:crosscuttingTo", crosscuttingOpdController.FindOPDCrosscuttingFrom)

	//manual ik
	router.POST("/manual_ik/create/:indikatorId", manualIKController.Create)
	router.PUT("/manual_ik/update/:indikatorId", manualIKController.Update)
	router.GET("/manual_ik/detail/:indikatorId", manualIKController.FindManualIKByIndikatorId)
	router.GET("/manual_ik/sasaran_opd/:indikatorId/:tahun", manualIKController.FindManualIKSasaranOpdByIndikatorId)
	router.GET("/manual_ik/pegawai/:nip/:kode_opd/:tahun", manualIKController.FindManualIKByPegawai)
	router.GET("/manual_ik/rekin/:rencana_kinerja_id", manualIKController.FindManualIKByRekin)

	//review
	router.POST("/review_pokin/create/:pokinId", reviewController.Create)
	router.PUT("/review_pokin/update/:id", reviewController.Update)
	router.DELETE("/review_pokin/delete/:id", reviewController.Delete)
	router.GET("/review_pokin/findall/:pokin_id", reviewController.FindAll)
	router.GET("/review_pokin/detail/:id", reviewController.FindById)
	router.GET("/review_pokin/tematik/:tahun", reviewController.FindAllReviewByTematik)
	router.GET("/review_pokin/opd/:kode_opd/:tahun", reviewController.FindAllReviewOpd)
	router.GET("/review_pokin/opd/:kode_opd/:tahun/download-pdf", reviewController.CetakPDFReviewOpd)

	// review tujuan opd
	router.POST("/review_tujuan_opd/create/:tujuanOpdId", reviewController.CreateTujuanOpd)
	router.PUT("/review_tujuan_opd/update/:id", reviewController.UpdateTujuanOpd)
	router.DELETE("/review_tujuan_opd/delete/:id", reviewController.DeleteTujuanOpd)
	router.GET("/review_tujuan_opd/findall/:tujuan_opd_id", reviewController.FindAllTujuanOpd)
	router.GET("/review_tujuan_opd/detail/:id", reviewController.FindByIdTujuanOpd)
	router.GET("/laporan/review_tujuan_opd/findall/:kode_opd", reviewController.FindAllLaporanTujuanOpd)
	router.GET("/cetak/laporan/review_tujuan_opd/:kode_opd", reviewController.CetakLaporanTujuanOpd)

	//periode
	router.POST("/periode/create", periodeController.Create)
	router.PUT("/periode/update/:id", periodeController.Update)
	router.GET("/periode/tahun/:tahun", periodeController.FindByTahun)
	router.GET("/periode/findall", periodeController.FindAll)
	router.GET("/periode/detail/:id", periodeController.FindById)
	router.DELETE("/periode/delete/:id", periodeController.Delete)

	//tujuan pemda
	router.POST("/tujuan_pemda/create", tujuanPemdaController.Create)
	router.PUT("/tujuan_pemda/update/:id", tujuanPemdaController.Update)
	router.DELETE("/tujuan_pemda/delete/:id", tujuanPemdaController.Delete)
	router.GET("/tujuan_pemda/detail/:id", tujuanPemdaController.FindById)
	router.GET("/tujuan_pemda/findall/:tahun/:jenis_periode", tujuanPemdaController.FindAll)
	router.PUT("/tujuan_pemda/update_periode/:id", tujuanPemdaController.UpdatePeriode)
	// router.GET("/tujuan_pemda/findall_with_pokin/:tahun_awal/:tahun_akhir/:jenis_periode", tujuanPemdaController.FindAllWithPokin)
	router.GET("/pohon_kinerja/pokin_with_periode/:pokin_id/:jenis_periode", tujuanPemdaController.FindPokinWithPeriode)
	router.GET("/tujuan_pemda/findall_with_pokin/:tahun_awal/:tahun_akhir/:jenis_periode", tujuanPemdaController.FindAllWithPokinRenstra)
	router.GET("/tujuan_pemda/ranwal/:tahun", tujuanPemdaController.FindTujuanPemdaRanwal)
	// router.GET("/tujuan_pemda/rankhir/:tahun/:jenis_periode", tujuanPemdaController.FindTujuanPemdaRankhir)
	// router.GET("/tujuan_pemda/penetapan/:tahun/:jenis_periode", tujuanPemdaController.FindTujuanPemdaPenetapan)
	router.GET("/tujuan_pemda/rankhir/:tahun", tujuanPemdaController.FindTujuanPemdaRankhirDual)
	router.GET("/tujuan_pemda/penetapan/:tahun", tujuanPemdaController.FindTujuanPemdaPenetapanDual)
	// v2 — filter tematik.tahun
	router.GET("/tujuan_pemda/v2/ranwal/:tahun", tujuanPemdaController.FindTujuanPemdaRanwalV2)
	router.GET("/tujuan_pemda/v2/rankhir/:tahun", tujuanPemdaController.FindTujuanPemdaRankhirDualV2)
	router.GET("/tujuan_pemda/v2/penetapan/:tahun", tujuanPemdaController.FindTujuanPemdaPenetapanDualV2)
	// router.POST("/tujuan_pemda/target/upsert/:jenis", tujuanPemdaController.UpsertTargetPemdaLayer)
	router.POST("/tujuan_pemda/target/rankhir/create", tujuanPemdaController.CreateTargetRankhir)
	router.POST("/tujuan_pemda/target/penetapan/create", tujuanPemdaController.CreateTargetPenetapan)
	router.PUT("/tujuan_pemda/target/rankhir/update", tujuanPemdaController.UpdateTargetRankhir)
	router.PUT("/tujuan_pemda/target/penetapan/update", tujuanPemdaController.UpdateTargetPenetapan)

	//sasaran pemda
	router.POST("/sasaran_pemda/create", sasaranPemdaController.Create)
	router.PUT("/sasaran_pemda/update/:id", sasaranPemdaController.Update)
	router.DELETE("/sasaran_pemda/delete/:id", sasaranPemdaController.Delete)
	router.GET("/sasaran_pemda/detail/:id", sasaranPemdaController.FindById)
	// router.GET("/sasaran_pemda/findall/:tahun", sasaranPemdaController.FindAll)
	router.GET("/sasaran_pemda/findall/tahun_awal/:tahun_awal/tahun_akhir/:tahun_akhir/jenis_periode/:jenis_periode", sasaranPemdaController.FindAllWithPokin)

	//renstra
	router.GET("/sasaran_pemda/ranwal/:tahun", sasaranPemdaController.FindSasaranPemdaRanwal)
	router.GET("/sasaran_pemda/rankhir/:tahun", sasaranPemdaController.FindSasaranPemdaRankhirDual)
	router.GET("/sasaran_pemda/penetapan/:tahun", sasaranPemdaController.FindSasaranPemdaPenetapanDual)
	// v2 — filter tematik.tahun
	router.GET("/sasaran_pemda/v2/ranwal/:tahun", sasaranPemdaController.FindSasaranPemdaRanwalV2)
	router.GET("/sasaran_pemda/v2/rankhir/:tahun", sasaranPemdaController.FindSasaranPemdaRankhirDualV2)
	router.GET("/sasaran_pemda/v2/penetapan/:tahun", sasaranPemdaController.FindSasaranPemdaPenetapanDualV2)
	router.POST("/sasaran_pemda/target/rankhir/create", sasaranPemdaController.CreateTargetRankhir)
	router.PUT("/sasaran_pemda/target/rankhir/update", sasaranPemdaController.UpdateTargetRankhir)
	router.POST("/sasaran_pemda/target/penetapan/create", sasaranPemdaController.CreateTargetPenetapan)
	router.PUT("/sasaran_pemda/target/penetapan/update", sasaranPemdaController.UpdateTargetPenetapan)
	router.GET("/sasaran_pemda/lock", sasaranPemdaController.FindAllLockSasaranPemda)
	router.GET("/sasaran_pemda/lock/:tahun", sasaranPemdaController.IsSasaranPemdaLocked)
	router.POST("/sasaran_pemda/lock/:tahun", sasaranPemdaController.LockSasaranPemda)
	router.DELETE("/sasaran_pemda/lock/:tahun", sasaranPemdaController.UnlockSasaranPemda)

	//permasalahan rekin
	router.POST("/permasalahan_rekin/create", permasalahanRekinController.Create)
	router.PUT("/permasalahan_rekin/update/:id", permasalahanRekinController.Update)
	router.GET("/permasalahan_rekin/findall/:rekinId", permasalahanRekinController.FindAll)
	router.GET("/permasalahan_rekin/detail/:id", permasalahanRekinController.FindById)
	router.DELETE("/permasalahan_rekin/delete/:id", permasalahanRekinController.Delete)

	//iku
	router.GET("/indikator_utama/periode/:tahun_awal/:tahun_akhir/:jenis_periode", ikuController.FindAll)
	router.GET("/indikator_utama/opd/:kode_opd/:tahun_awal/:tahun_akhir/:jenis_periode", ikuController.FindAllIkuOpd)
	router.PUT("/indikator_utama/status/:indikator_id", ikuController.UpdateIkuActive)
	router.PUT("/indikator_utama/opd/status/:kode_indikator", ikuController.UpdateIkuOpdActive)
	// v2 — IKU Pemda filter tematik.tahun (3 jenis)
	router.GET("/iku_pemda/v2/ranwal/:tahun", ikuController.FindIkuPemdaRanwalV2)
	router.GET("/iku_pemda/v2/rankhir/:tahun", ikuController.FindIkuPemdaRankhirDualV2)
	router.GET("/iku_pemda/v2/penetapan/:tahun", ikuController.FindIkuPemdaPenetapanDualV2)

	//sasaran opd
	// router.GET("/sasaran_opd/findall/:kode_opd/:tahun_awal/:tahun_akhir/:jenis_periode", sasaranOpdController.FindAll)
	router.GET("/sasaran_opd/detail/:id", sasaranOpdController.FindById)
	router.POST("/sasaran_opd/create", sasaranOpdController.Create)
	router.PUT("/sasaran_opd/update/:id", sasaranOpdController.Update)
	router.DELETE("/sasaran_opd/delete/:id", sasaranOpdController.Delete)
	router.GET("/sasaran_opd/pokin/:id_pokin/tahun/:tahun", sasaranOpdController.FindByIdPokin)
	router.GET("/sasaran_opd/renja/:kode_opd/:tahun/:jenis_periode", sasaranOpdController.FindByTahun)
	router.GET("/sasaran_opd/pegawai_level_1/:nip/:kode_opd/:tahun", sasaranOpdController.FindByNipAndOpd)

	//visi pemda
	router.POST("/visi_pemda/create", visiPemdaController.Create)
	router.PUT("/visi_pemda/update/:id", visiPemdaController.Update)
	router.DELETE("/visi_pemda/delete/:id", visiPemdaController.Delete)
	// router.GET("/visi_pemda/findall/tahunawal/:tahun_awal/tahunakhir/:tahun_akhir/jenisperiode/:jenis_periode", visiPemdaController.FindAll)
	router.GET("/visi_pemda/findall/tahun/:tahun_awal/jenisperiode/:jenis_periode", visiPemdaController.FindAll)
	router.GET("/visi_pemda/detail/:id", visiPemdaController.FindById)

	//misi pemda
	router.POST("/misi_pemda/create", misiPemdaController.Create)
	router.PUT("/misi_pemda/update/:id", misiPemdaController.Update)
	router.DELETE("/misi_pemda/delete/:id", misiPemdaController.Delete)
	// router.GET("/misi_pemda/findall/tahunawal/:tahun_awal/tahunakhir/:tahun_akhir/jenisperiode/:jenis_periode", misiPemdaController.FindAll)
	router.GET("/misi_pemda/findall/tahun/:tahun_awal/jenisperiode/:jenis_periode", misiPemdaController.FindAll)
	router.GET("/misi_pemda/detail/:id", misiPemdaController.FindById)
	router.GET("/misi_pemda/findbyvisi/:id_visi", misiPemdaController.FindByIdVisi)

	//subkegiatan opd
	router.POST("/subkegiatanopd/create", subKegiatanTerpilihController.CreateOpd)
	router.DELETE("/subkegiatanopd/delete/:id", subKegiatanTerpilihController.DeleteOpd)
	router.PUT("/subkegiatanopd/update/:id", subKegiatanTerpilihController.UpdateOpd)
	router.GET("/subkegiatanopd/findall/:kode_opd/:tahun", subKegiatanTerpilihController.FindAllOpd)
	router.GET("/subkegiatanopd/detail/:id", subKegiatanTerpilihController.FindById)
	router.GET("/subkegiatanopd/bidangurusan/:kode_opd", subKegiatanTerpilihController.FindAllSubkegiatanByBidangUrusanOpd)

	//matrix renstra
	//sudah ditambahkan audited event
	router.GET("/matrix_renstra/opd/:kode_opd", matrixRenstraController.GetByKodeSubKegiatan)
	router.GET("/matrix_renstra/v2/opd/:kode_opd", matrixRenstraController.GetByKodeSubKegiatanVersiKedua)
	router.GET("/matrix_renstra/v3/opd/:kode_opd", matrixRenstraController.GetByKodeSubKegiatanVersiKetiga)
	router.POST("/matrix_renstra/upsert_anggaran", matrixRenstraController.UpsertAnggaran)
	router.DELETE("/matrix_renstra/indikator/delete/:kode_indikator", matrixRenstraController.DeleteIndikator)
	router.POST("/matrix_renstra/indikator/upsert", matrixRenstraController.UpsertBatchIndikator)
	router.POST("/matrix_renstra/indikator/create", matrixRenstraController.CreateIndikatorV2)
	router.PUT("/matrix_renstra/indikator/update", matrixRenstraController.UpdateIndikatorRenstra)
	router.POST("/matrix_renstra/target/upsert", matrixRenstraController.UpsertTarget)
	router.GET("/matrix-renstra/pengampu-subkegiatan", matrixRenstraController.GetPengampuSubKegiatan)

	// outcome matrix
	router.GET("/outcome_matrix", outcomeMatrixController.FindAll)
	router.GET("/outcome_matrix/detail/:id", outcomeMatrixController.FindById)
	router.POST("/outcome_matrix/create", outcomeMatrixController.Create)
	router.PUT("/outcome_matrix/update/:id", outcomeMatrixController.Update)
	router.DELETE("/outcome_matrix/delete/:id", outcomeMatrixController.Delete)
	router.POST("/outcome_matrix/batch", outcomeMatrixController.UpsertBatch)

	//cascading opd
	router.GET("/cascading_opd/findall/:kode_opd/:tahun", cascadingOpdController.FindAll)

	//rincian belanja
	router.GET("/rincian_belanja/asn/:pegawai_id/:tahun", rincianBelanjaController.FindRincianBelanjaAsn)
	router.POST("/rincian_belanja/create", rincianBelanjaController.Create)
	router.PUT("/rincian_belanja/update/:renaksiId", rincianBelanjaController.Update)
	router.GET("/rincian_belanja/pegawai/:pegawai_id/:tahun", rincianBelanjaController.LaporanRincianBelanjaPegawai)
	router.POST("/rincian_belanja/upsert", rincianBelanjaController.Upsert)

	router.GET("/rincian_belanja/laporan", rincianBelanjaController.LaporanRincianBelanjaOpd)

	//kelompok anggaran
	router.POST("/kelompok_anggaran/create", kelompokAnggaranController.Create)
	router.GET("/kelompok_anggaran/findall", kelompokAnggaranController.FindAll)
	router.GET("/kelompok_anggaran/detail/:id", kelompokAnggaranController.FindById)

	//clonning pohon kinerja opd
	router.POST("/pohon_kinerja_opd/clone", pohonKinerjaOpdController.Clone)
	router.GET("/pohon_kinerja_opd/check_pokin/:kode_opd/:tahun", pohonKinerjaOpdController.CheckPokinExistsByTahun)

	//count pokin pemda in opd
	router.GET("/pohon_kinerja_opd/count_pokin_pemda/:kode_opd/:tahun", pohonKinerjaOpdController.CountPokinPemda)

	//Isustrategis pemda in perencanaan
	router.GET("/tematik_pemda/:tahun", pohonKinerjaAdminController.FindAllTematik)
	router.GET("/rekap_outcome/:tahun", pohonKinerjaAdminController.FindSubTematik)
	router.GET("/rekap_intermediate/:tahun", pohonKinerjaAdminController.RekapIntermediate)

	//Master Program Unggulan
	router.GET("/program_unggulan/findall", programUnggulanController.FindAll)
	router.GET("/program_unggulan/detail/:id", programUnggulanController.FindById)
	router.POST("/program_unggulan/create", programUnggulanController.Create)
	router.PUT("/program_unggulan/update/:id", programUnggulanController.Update)
	router.DELETE("/program_unggulan/delete/:id", programUnggulanController.Delete)
	router.GET("/program_unggulan/findall/:tahun_awal/:tahun_akhir", programUnggulanController.FindAll)
	router.GET("/program_unggulan/findbykodeprogramunggulan/:kode_program_unggulan", programUnggulanController.FindByKodeProgramUnggulan)
	router.GET("/program_unggulan/findbyopd_and_tahun/:kode_opd/:tahun", programUnggulanController.FindByTahun)
	router.GET("/program_unggulan/findunusedbytahun/:tahun", programUnggulanController.FindUnusedByTahun)
	router.POST("/program_unggulan/findbyidterkait", programUnggulanController.FindByIdTerkait)
	router.POST("/program_unggulan/createopd", programUnggulanController.CreateOpdProgramUnggulan)
	router.DELETE("/program_unggulan/deleteopd/:id", programUnggulanController.DeleteOpdProgramUnggulan)

	//Master Program Prioritas Pusat
	router.GET("/program_prioritas_pusat/findall", programPrioritasPusatController.FindAll)
	router.GET("/program_prioritas_pusat/detail/:id", programPrioritasPusatController.FindById)
	router.POST("/program_prioritas_pusat/create", programPrioritasPusatController.Create)
	router.PUT("/program_prioritas_pusat/update/:id", programPrioritasPusatController.Update)
	router.DELETE("/program_prioritas_pusat/delete/:id", programPrioritasPusatController.Delete)
	router.GET("/program_prioritas_pusat/findall/:tahun_awal/:tahun_akhir", programPrioritasPusatController.FindAll)
	router.GET("/program_prioritas_pusat/findbykodeprogramprioritaspusat/:kode_program_prioritas_pusat", programPrioritasPusatController.FindByKodeProgramPrioritasPusat)
	router.GET("/program_prioritas_pusat/findbytahun/:tahun", programPrioritasPusatController.FindByTahun)
	router.GET("/program_prioritas_pusat/findunusedbytahun/:tahun", programPrioritasPusatController.FindUnusedByTahun)
	router.POST("/program_prioritas_pusat/findbyidterkait", programPrioritasPusatController.FindByIdTerkait)

	//Master IKK
	router.GET("/ikk/findpokin/:level_pohon/:kode_opd", ikkController.FindByKodeOpd)
	router.GET("/ikk/findall/:kode_opd", ikkController.FindAll)
	router.GET("/ikk/detail/:id", ikkController.FindById)
	router.GET("/ikk/pokin/:pokin_id", ikkController.FindIkkPokinById)
	router.POST("/ikk/create", ikkController.Create)
	router.PUT("/ikk/update/:id", ikkController.Update)
	router.DELETE("/ikk/delete/:id", ikkController.Delete)
	router.POST("/ikk/select_ikk/create", ikkController.PilihIkk)
	router.DELETE("/ikk/select_ikk/delete/:id", ikkController.DeletePilihanIkk)

	//Master Potensi Perangkat Daerah
	router.POST("/ppd/create", ppdController.Create)
	router.PUT("/ppd/update/:id", ppdController.Update)
	router.DELETE("/ppd/delete/:id", ppdController.Delete)
	router.GET("/ppd/findall/:kode_opd", ppdController.FindAll)
	router.POST("/ppd/find-by-ids", ppdController.FindByIds)

	//Master NSPK
	router.POST("/nspk/create", nspkController.Create)
	router.PUT("/nspk/update/:id", nspkController.Update)
	router.DELETE("/nspk/delete/:id", nspkController.Delete)
	router.GET("/nspk/findall/:kode_opd", nspkController.FindAll)

	//Master Jenis Inovasi
	router.POST("/jenis-inovasi/create", jenisinovasiController.Create)
	router.PUT("/jenis-inovasi/update/:id", jenisinovasiController.Update)
	router.DELETE("/jenis-inovasi/delete/:id", jenisinovasiController.Delete)
	router.GET("/jenis-inovasi/findall", jenisinovasiController.FindAll)

	// NSPK Opd
	router.POST("/nspk-opd/create", nspkopdController.Create)
	router.PUT("/nspk-opd/update/:id", nspkopdController.Update)
	router.DELETE("/nspk-opd/delete/:id", nspkopdController.Delete)
	router.GET("/nspk-opd/findall/:kode_opd", nspkopdController.FindAll)

	//Master Isu KLHS
	router.POST("/isu-klhs/create", isuKlhsController.Create)
	router.PUT("/isu-klhs/update/:id", isuKlhsController.Update)
	router.DELETE("/isu-klhs/delete/:id", isuKlhsController.Delete)
	router.GET("/isu-klhs/findall/:kode_opd", isuKlhsController.FindAll)
	router.POST("/isu-klhs/find-by-ids", isuKlhsController.FindByIds)

	//Master Isu Global
	router.POST("/isu-global/create", isuGlobalController.Create)
	router.PUT("/isu-global/update/:id", isuGlobalController.Update)
	router.DELETE("/isu-global/delete/:id", isuGlobalController.Delete)
	router.GET("/isu-global/findall/:kode_opd", isuGlobalController.FindAll)
	router.POST("/isu-global/find-by-ids", isuGlobalController.FindByIds)

	//Master Isu Nasional
	router.POST("/isu-nasional/create", isuNasionalController.Create)
	router.PUT("/isu-nasional/update/:id", isuNasionalController.Update)
	router.DELETE("/isu-nasional/delete/:id", isuNasionalController.Delete)
	router.GET("/isu-nasional/findall/:kode_opd", isuNasionalController.FindAll)
	router.POST("/isu-nasional/find-by-ids", isuNasionalController.FindByIds)

	//Master Isu Regional
	router.POST("/isu-regional/create", isuRegionalController.Create)
	router.PUT("/isu-regional/update/:id", isuRegionalController.Update)
	router.DELETE("/isu-regional/delete/:id", isuRegionalController.Delete)
	router.GET("/isu-regional/findall/:kode_opd", isuRegionalController.FindAll)
	router.POST("/isu-regional/find-by-ids", isuRegionalController.FindByIds)

	// IKD
	router.GET("/ikd/findall/:kode_opd/:tahun/:jenis_periode", ikdController.FindAll)
	router.POST("/ikd/select_program_opd/create", ikdController.Create)
	router.DELETE("/ikd/select_program_opd/delete/:id", ikdController.Delete)
	router.PUT("/ikd/select_program_opd/lock/:id", ikdController.LockProgramOpdTerpilih)
	router.PUT("/ikd/select_program_opd/unlock/:id", ikdController.UnlockProgramOpdTerpilih)

	//matrix renja
	router.GET("/matrix_renja/ranwal/:kode_opd/:tahun", matrixRenjaController.GetRenjaRanwal)
	router.GET("/matrix_renja/rankhir/:kode_opd/:tahun", matrixRenjaController.GetRenjaRankhir)
	router.GET("/matrix_renja/penetapan/:kode_opd/:tahun", matrixRenjaController.GetRenjaPenetapan)
	router.POST("/matrix_renja/indikator/ranwal/upsert", matrixRenjaController.UpsertBatchIndikatorRenjaRanwal)
	router.POST("/matrix_renja/indikator/rankhir/upsert", matrixRenjaController.UpsertBatchIndikatorRenjaRankhir)
	router.POST("/matrix_renja/indikator/penetapan/upsert", matrixRenjaController.UpsertBatchIndikatorRenjaPenetapan)
	router.POST("/matrix_renja/anggaran_penetapan/upsert", matrixRenjaController.UpsertAnggaran)
	// CRUD target per layer
	router.PUT("/matrix_renja/target/rankhir", matrixRenjaController.UpsertTargetRankhir)
	router.PUT("/matrix_renja/target/penetapan", matrixRenjaController.UpsertTargetPenetapan)
	router.DELETE("/matrix_renja/target/rankhir/:kode_indikator/:tahun", matrixRenjaController.DeleteTargetRankhir)
	router.DELETE("/matrix_renja/target/penetapan/:kode_indikator/:tahun", matrixRenjaController.DeleteTargetPenetapan)
	// CRUD pagu per jenis
	router.POST("/matrix_renja/pagu/ranwal", matrixRenjaController.UpsertPaguRanwal)
	router.POST("/matrix_renja/pagu/rankhir", matrixRenjaController.UpsertPaguRankhir)
	router.POST("/matrix_renja/pagu/penetapan", matrixRenjaController.UpsertPaguPenetapan)

	// matrix renja v2 — program indikator dari master table
	router.GET("/matrix_renja/v2/ranwal/:kode_opd/:tahun", matrixRenjaController.GetRenjaRanwalV2)
	router.GET("/matrix_renja/v2/rankhir/:kode_opd/:tahun", matrixRenjaController.GetRenjaRankhirV2)
	router.GET("/matrix_renja/v2/penetapan/:kode_opd/:tahun", matrixRenjaController.GetRenjaPenetapanV2)

	// CRUD target program kegiatan (tb_target_program_kegiatan) — per jenis
	router.POST("/target_program_kegiatan/renstra/create", targetProgramKegiatanController.CreateRenstra)
	router.POST("/target_program_kegiatan/renja/create", targetProgramKegiatanController.CreateRenja)
	router.POST("/target_program_kegiatan/rankhir/create", targetProgramKegiatanController.CreateRankhir)
	router.POST("/target_program_kegiatan/penetapan/create", targetProgramKegiatanController.CreatePenetapan)
	router.PUT("/target_program_kegiatan/renstra/update/:id", targetProgramKegiatanController.UpdateRenstra)
	router.PUT("/target_program_kegiatan/renja/update/:id", targetProgramKegiatanController.UpdateRenja)
	router.PUT("/target_program_kegiatan/rankhir/update/:id", targetProgramKegiatanController.UpdateRankhir)
	router.PUT("/target_program_kegiatan/penetapan/update/:id", targetProgramKegiatanController.UpdatePenetapan)
	router.DELETE("/target_program_kegiatan/delete/:id", targetProgramKegiatanController.Delete)
	router.GET("/target_program_kegiatan/detail/:id", targetProgramKegiatanController.FindById)
	router.GET("/target_program_kegiatan/findall/:kode_indikator/:kode_opd", targetProgramKegiatanController.FindByKodeIndikatorAndKodeOpd)

	//Api Internal Consume
	router.GET("/api/pokin_opd/findall/:kode_opd/:tahun", pohonKinerjaOpdController.FindAll)
	router.GET("/api/pokin_pemda/subtematik/:tahun", pohonKinerjaAdminController.FindSubTematik)
	router.GET("/pohon_kinerja/pokin_atasan/:id", pohonKinerjaOpdController.FindPokinAtasan)
	router.GET("/rekin/atasan/:rekin_id", rencanaKinerjaController.FindRekinAtasan)
	router.GET("/api_internal/rencana_kinerja/findall", rencanaKinerjaController.FindAll)

	//findcascadingopd by
	router.GET("/cascading_opd/findbyrekin/:rekin_id", cascadingOpdController.FindByRekinPegawaiAndId)
	router.GET("/cascading_opd/findbypokin/:pokin_id", cascadingOpdController.FindByIdPokin)
	router.GET("/cascading_opd/findbynip/:nip/:tahun", cascadingOpdController.FindByNip)
	router.POST("/cascading_opd/findbymultiplerekin", cascadingOpdController.FindByMultipleRekinPegawai)

	//control pokin opd
	router.GET("/pohon_kinerja_opd/control_pokin_opd/:kode_opd/:tahun", pohonKinerjaOpdController.ControlPokinOpd)
	router.GET("/user/cek_admin_opd", userController.CekAdminOpd)
	router.GET("/pohon_kinerja_opd/leaderboard_pokin_opd/:tahun", pohonKinerjaOpdController.LeaderboardPokinOpd)
	router.GET("/pohon_kinerja_opd/cetak/:kode_opd/:tahun", pohonKinerjaOpdController.Cetak)

	//bidang urusan terpilih opd
	router.POST("/bidang_urusan_opd/create", bidangUrusanController.CreateOPD)
	router.DELETE("/bidang_urusan_opd/delete/:id", bidangUrusanController.DeleteOPD)
	router.GET("/bidang_urusan_opd/findall/:kode_opd", bidangUrusanController.FindBidangUrusanTerpilihByKodeOpd)

	// PK
	router.GET("/pk_opd/:kode_opd/:tahun", pkController.FindAllPkOpdTahunan)
	router.POST("/pk_opd/hubungkan", pkController.HubungkanRekin)
	router.POST("/pk_opd/hubungkan_atasan", pkController.HubungkanAtasan)
	router.POST("/pk_opd/kunci_pk", pkController.KunciPK)
	router.POST("/pk_opd/buka_kunci_pk", pkController.BukaKunciPK)
	router.GET("/pk/penetapan", pkController.PkPenetapan)

	//clone rekin
	router.POST("/rencana_kinerja/clone/:rekin_id/:tahun_tujuan", rencanaKinerjaController.CloneRencanaKinerja)
	router.POST("/rencana_kinerja/clone_by_kode_opd", rencanaKinerjaController.CloneRencanaKinerjaByKodeOpd)

	// datamaster
	// RB
	router.GET("/datamaster/rb", dataMasterController.DataRB)
	router.POST("/datamaster/rb/create", dataMasterController.CreateRB)
	router.PUT("/datamaster/rb/:rb_id/update", dataMasterController.UpdateRB)
	router.DELETE("/datamaster/rb/:rb_id/delete", dataMasterController.DeleteRB)
	router.GET("/datamaster/rb/findByTahun/:tahunNext", dataMasterController.FindByTahun)
	router.GET("/datamaster/rb/laporanByTahun/:tahunNext/:jenisRB", dataMasterController.LaporanByTahun)
	//tujuan OPD NEW
	router.GET("/tujuan_opd/renstra/:kode_opd/:tahun_awal/:tahun_akhir", tujuanOpdController.FindTujuanOpdRenstra)
	//tujuan opd renja
	router.POST("/tujuan_opd/renja/ranwal/indikator/create/:tujuanOpdId", tujuanOpdController.CreateTujuanRenjaRanwalIndikator)
	router.PUT("/tujuan_opd/renja/ranwal/indikator/update/:kodeIndikator", tujuanOpdController.UpdateTujuanRenjaRanwalIndikator)
	router.DELETE("/tujuan_opd/renja/indikator/delete/:kodeIndikator", tujuanOpdController.DeleteTujuanRenjaIndikator)
	router.POST("/tujuan_opd/renja/rankhir/indikator/create/:tujuanOpdId", tujuanOpdController.CreateTujuanRenjaRankhirIndikator)
	router.PUT("/tujuan_opd/renja/rankhir/indikator/update/:kodeIndikator", tujuanOpdController.UpdateTujuanRenjaRankhirIndikator)
	router.GET("/tujuan_opd/ranwal/:kode_opd/:tahun", tujuanOpdController.FindTujuanOpdRanwal)
	router.GET("/tujuan_opd/rankhir/:kode_opd/:tahun", tujuanOpdController.FindTujuanOpdRankhir)
	// router.GET("/tujuan_opd/penetapan/:kode_opd/:tahun", tujuanOpdController.FindTujuanOpdPenetapan)
	router.POST("/tujuan_opd/renja/penetapan/indikator/create/:tujuanOpdId", tujuanOpdController.CreateTujuanRenjaPenetapanIndikator)
	router.PUT("/tujuan_opd/renja/penetapan/indikator/update/:kodeIndikator", tujuanOpdController.UpdateTujuanRenjaPenetapanIndikator)

	// Sasaran OPD - Renstra & Renja
	router.GET("/sasaran_opd/renstra/:kode_opd/:tahun_awal/:tahun_akhir/:jenis_periode", sasaranOpdController.FindSasaranRenstra)
	router.GET("/sasaran_opd/ranwal/:kode_opd/:tahun", sasaranOpdController.FindSasaranRanwal)
	router.GET("/sasaran_opd/rankhir/:kode_opd/:tahun", sasaranOpdController.FindSasaranRankhir)
	router.GET("/sasaran_opd/penetapan/:kode_opd/:tahun", sasaranOpdController.FindSasaranPenetapan)
	router.POST("/sasaran_opd/hide/:id_pokin", sasaranOpdController.HideSasaranOpd)
	router.DELETE("/sasaran_opd/unhide/:id_pokin", sasaranOpdController.UnhideSasaranOpd)

	//sasaran renja
	router.POST("/sasaran_opd/renja/ranwal/indikator/create/:sasaranopdId", sasaranOpdController.CreateIndikatorRanwal)
	router.PUT("/sasaran_opd/renja/ranwal/indikator/update/:kodeIndikator", sasaranOpdController.UpdateIndikatorRanwal)
	router.DELETE("/sasaran_opd/renja/indikator/delete/:kodeIndikator", sasaranOpdController.DeleteIndikatorTargetRenja)
	router.POST("/sasaran_opd/renja/rankhir/indikator/create/:sasaranopdId", sasaranOpdController.CreateIndikatorRankhir)
	router.PUT("/sasaran_opd/renja/rankhir/indikator/update/:kodeIndikator", sasaranOpdController.UpdateIndikatorRankhir)
	router.POST("/sasaran_opd/renja/penetapan/indikator/create/:sasaranopdId", sasaranOpdController.CreateIndikatorPenetapan)
	router.PUT("/sasaran_opd/renja/penetapan/indikator/update/:kodeIndikator", sasaranOpdController.UpdateIndikatorPenetapan)

	// tujuan opd layer target CRUD (target-only, indikator dari renstra)
	router.POST("/sasaran_opd/rankhir/target/create", sasaranOpdController.CreateTargetRankhirOpdLayer)
	router.PUT("/sasaran_opd/rankhir/target/update", sasaranOpdController.UpdateTargetRankhirOpdLayer)
	router.DELETE("/sasaran_opd/rankhir/target/delete/:kode_indikator/:tahun", sasaranOpdController.DeleteTargetRankhirOpdLayer)
	router.POST("/sasaran_opd/penetapan/target/create", sasaranOpdController.CreateTargetPenetapanOpd)
	router.PUT("/sasaran_opd/penetapan/target/update", sasaranOpdController.UpdateTargetPenetapanOpd)
	router.DELETE("/sasaran_opd/penetapan/target/delete/:kode_indikator/:tahun", sasaranOpdController.DeleteTargetPenetapanOpd)

	// PPTK
	router.GET("/pptk/findall/:kode_opd/:tahun", pptkController.FindAll)
	// router.GET("/pptk/findall-nip/:nip/:tahun", pptkController.FindAllByNip)
	router.GET("/pptk/detail/:id", pptkController.FindById)
	router.POST("/pptk/create", pptkController.Create)
	router.PUT("/pptk/update/:id", pptkController.Update)
	router.DELETE("/pptk/delete/:id", pptkController.Delete)

	// IKU Renja Opd
	router.GET("/iku_renja_opd/ranwal/:kode_opd/:tahun", ikuController.FindAllIkuRenjaOpdRanwal)
	router.GET("/iku_renja_opd/rankhir/:kode_opd/:tahun", ikuController.FindAllIkuRenjaOpdRankhir)
	router.GET("/iku_renja_opd/penetapan/:kode_opd/:tahun", ikuController.FindAllIkuRenjaOpdPenetapan)

	// Leaderboard Hidden
	router.POST("/leaderboard_rekin_hidden/upsert", pohonKinerjaOpdController.UpsertLeaderboardHidden)
	router.GET("/leaderboard_rekin_hidden/findall/:tahun", pohonKinerjaOpdController.FindLeaderboardHiddenKodeOpds)

	// IKM
	router.GET("/ikm_pemda/findall_periode", indikatorController.FindAllPeriode)
	router.GET("/ikm_pemda/findbyid/:id", indikatorController.FindById)
	router.POST("/ikm_pemda", indikatorController.Create)
	router.PUT("/ikm_pemda/:id", indikatorController.Update)
	router.DELETE("/ikm_pemda/:id", indikatorController.Delete)

	//delete crosscutting opd
	router.DELETE("/crosscutting_opd/delete_crosscutting_diterima/:crosscuttingId", crosscuttingOpdController.DeleteCrosscuttingDiterima)

	//tujuan opd penetapan
	router.GET("/tujuan_opd/penetapan/:kode_opd/:tahun", tujuanOpdController.TujuanOpdPenetapan)

	// tujuan opd layer target CRUD (target-only, indikator dari renstra)
	router.POST("/tujuan_opd/rankhir/target/create", tujuanOpdController.CreateTargetRankhirOpdLayer)
	router.PUT("/tujuan_opd/rankhir/target/update", tujuanOpdController.UpdateTargetRankhirOpdLayer)
	router.DELETE("/tujuan_opd/rankhir/target/delete/:kode_indikator/:tahun", tujuanOpdController.DeleteTargetRankhirOpdLayer)
	router.POST("/tujuan_opd/penetapan/target/create", tujuanOpdController.CreateTargetPenetapanOpd)
	router.PUT("/tujuan_opd/penetapan/target/update", tujuanOpdController.UpdateTargetPenetapanOpd)
	router.DELETE("/tujuan_opd/penetapan/target/delete/:kode_indikator/:tahun", tujuanOpdController.DeleteTargetPenetapanOpd)

	// tujuan opd lock

	router.GET("/tujuan_opd/lock/:kode_opd/:tahun", tujuanOpdController.IsTujuanOpdLocked)
	router.POST("/tujuan_opd/lock/:kode_opd/:tahun", tujuanOpdController.LockTujuanOpd)
	router.DELETE("/tujuan_opd/lock/:kode_opd/:tahun", tujuanOpdController.UnlockTujuanOpd)

	// sasaran opd lock

	router.GET("/sasaran_opd/lock/:kode_opd/:tahun", sasaranOpdController.IsSasaranOpdLocked)
	router.POST("/sasaran_opd/lock/:kode_opd/:tahun", sasaranOpdController.LockSasaranOpd)
	router.DELETE("/sasaran_opd/lock/:kode_opd/:tahun", sasaranOpdController.UnlockSasaranOpd)

	//tujuan pemda lock
	router.GET("/tujuan_pemda/lock", tujuanPemdaController.FindAllLockTujuanPemda)
	router.GET("/tujuan_pemda/lock/:tahun", tujuanPemdaController.IsTujuanPemdaLocked)
	router.POST("/tujuan_pemda/lock/:tahun", tujuanPemdaController.LockTujuanPemda)
	router.DELETE("/tujuan_pemda/lock/:tahun", tujuanPemdaController.UnlockTujuanPemda)

	// report tematik (opd in tematik)
	router.GET("/listOpdTematik/:idPokin", pohonKinerjaAdminController.FindPokinAdminByIdHierarkiOpdView)
	//tujuan pemda hide/unhide
	router.POST("/tujuan_pemda/hide/:id", tujuanPemdaController.HideTujuanPemda)
	router.DELETE("/tujuan_pemda/unhide/:id", tujuanPemdaController.UnhideTujuanPemda)

	router.GET("/rencana-aksi-opd/:sasaran_opd_id/:tahun", rencanaAksiOpdController.FindBySasaranOpdAndTahun)
	router.POST("/rencana-aksi-opd/sync_jadwal/:rekin_id", rencanaAksiOpdController.SyncJadwalPelaksanaan)
	router.POST("/rencana-aksi-opd/create", rencanaAksiOpdController.Create)
	router.PUT("/rencana-aksi-opd/update/:id", rencanaAksiOpdController.Update)
	router.DELETE("/rencana-aksi-opd/delete/:id", rencanaAksiOpdController.Delete)
	router.GET("/renaksi-opd/detail/:id", rencanaAksiOpdController.FindById)
	router.GET("/sasaran_opd/all/:kode_opd/:tahun", rencanaAksiOpdController.FindAllSasaranByTahun)
	// router.GET("/rencana-aksi-opd/sasaran/:sasaran_opd_id/:tahun", rencanaAksiOpdController.FindBySasaranOpdAndTahun)
	router.POST("/lock-renaksi-opd/lock/:kode_opd/:tahun", lockRenaksiOpdController.Lock)
	router.DELETE("/lock-renaksi-opd/lock/:kode_opd/:tahun/:id", lockRenaksiOpdController.Unlock)
	router.GET("/lock-renaksi-opd/lock/:kode_opd/:tahun/:id", lockRenaksiOpdController.FindById)
	router.GET("/lock-renaksi-opd/lock/:kode_opd/:tahun", lockRenaksiOpdController.FindAll)

	// cetak pdf laporan kak
	router.GET("/laporan-kak/:rencanaKinerjaId/:pegawaiId/download-pdf", pdfkakController.CetakPDFKak)

	return router
}
