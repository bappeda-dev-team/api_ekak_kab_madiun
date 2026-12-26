//go:build wireinject
// +build wireinject

package main

import (
	"ekak_kabupaten_madiun/app"
	"ekak_kabupaten_madiun/controller"
	"ekak_kabupaten_madiun/dataseeder"
	"ekak_kabupaten_madiun/internal"
	"ekak_kabupaten_madiun/middleware"
	"ekak_kabupaten_madiun/repository"
	"ekak_kabupaten_madiun/service"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/wire"
	"github.com/julienschmidt/httprouter"
)

var rencanaKinerjaSet = wire.NewSet(
	repository.NewRencanaKinerjaRepositoryImpl,
	wire.Bind(new(repository.RencanaKinerjaRepository), new(*repository.RencanaKinerjaRepositoryImpl)),
	service.NewRencanaKinerjaServiceImpl,
	wire.Bind(new(service.RencanaKinerjaService), new(*service.RencanaKinerjaServiceImpl)),
	controller.NewRencanaKinerjaControllerImpl,
	wire.Bind(new(controller.RencanaKinerjaController), new(*controller.RencanaKinerjaControllerImpl)),
)

var rencanaAksiSet = wire.NewSet(
	repository.NewRencanaAksiRepositoryImpl,
	wire.Bind(new(repository.RencanaAksiRepository), new(*repository.RencanaAksiRepositoryImpl)),
	service.NewRencanaAksiServiceImpl,
	wire.Bind(new(service.RencanaAksiService), new(*service.RencanaAksiServiceImpl)),
	controller.NewRencanaAksiControllerImpl,
	wire.Bind(new(controller.RencanaAksiController), new(*controller.RencanaAksiControllerImpl)),
)

var pelaksanaanRencanaAksiSet = wire.NewSet(
	repository.NewPelaksanaanRencanaAksiRepositoryImpl,
	wire.Bind(new(repository.PelaksanaanRencanaAksiRepository), new(*repository.PelaksanaanRencanaAksiRepositoryImpl)),
	service.NewPelaksanaanRencanaAksiServiceImpl,
	wire.Bind(new(service.PelaksanaanRencanaAksiService), new(*service.PelaksanaanRencanaAksiServiceImpl)),
	controller.NewPelaksanaanRencanaAksiControllerImpl,
	wire.Bind(new(controller.PelaksanaanRencanaAksiController), new(*controller.PelaksanaanRencanaAksiControllerImpl)),
)

var usulanMusrebangSet = wire.NewSet(
	repository.NewUsulanMusrebangRepositoryImpl,
	wire.Bind(new(repository.UsulanMusrebangRepository), new(*repository.UsulanMusrebangRepositoryImpl)),
	service.NewUsulanMusrebangServiceImpl,
	wire.Bind(new(service.UsulanMusrebangService), new(*service.UsulanMusrebangServiceImpl)),
	controller.NewUsulanMusrebangControllerImpl,
	wire.Bind(new(controller.UsulanMusrebangController), new(*controller.UsulanMusrebangControllerImpl)),
)

var usulanMandatoriSet = wire.NewSet(
	repository.NewUsulanMandatoriRepositoryImpl,
	wire.Bind(new(repository.UsulanMandatoriRepository), new(*repository.UsulanMandatoriRepositoryImpl)),
	service.NewUsulanMandatoriServiceImpl,
	wire.Bind(new(service.UsulanMandatoriService), new(*service.UsulanMandatoriServiceImpl)),
	controller.NewUsulanMandatoriControllerImpl,
	wire.Bind(new(controller.UsulanMandatoriController), new(*controller.UsulanMandatoriControllerImpl)),
)

var usulanPokokPikiranSet = wire.NewSet(
	repository.NewUsulanPokokPikiranRepositoryImpl,
	wire.Bind(new(repository.UsulanPokokPikiranRepository), new(*repository.UsulanPokokPikiranRepositoryImpl)),
	service.NewUsulanPokokPikiranServiceImpl,
	wire.Bind(new(service.UsulanPokokPikiranService), new(*service.UsulanPokokPikiranServiceImpl)),
	controller.NewUsulanPokokPikiranControllerImpl,
	wire.Bind(new(controller.UsulanPokokPikiranController), new(*controller.UsulanPokokPikiranControllerImpl)),
)

var usulanInisiatifSet = wire.NewSet(
	repository.NewUsulanInisiatifRepositoryImpl,
	wire.Bind(new(repository.UsulanInisiatifRepository), new(*repository.UsulanInisiatifRepositoryImpl)),
	service.NewUsulanInisiatifServiceImpl,
	wire.Bind(new(service.UsulanInisiatifService), new(*service.UsulanInisiatifServiceImpl)),
	controller.NewUsulanInisiatifControllerImpl,
	wire.Bind(new(controller.UsulanInisiatifController), new(*controller.UsulanInisiatifControllerImpl)),
)

var usulanTerpilihSet = wire.NewSet(
	repository.NewUsulanTerpilihRepositoryImpl,
	wire.Bind(new(repository.UsulanTerpilihRepository), new(*repository.UsulanTerpilihRepositoryImpl)),
	service.NewUsulanTerpilihServiceImpl,
	wire.Bind(new(service.UsulanTerpilihService), new(*service.UsulanTerpilihServiceImpl)),
	controller.NewUsulanTerpilihControllerImpl,
	wire.Bind(new(controller.UsulanTerpilihController), new(*controller.UsulanTerpilihControllerImpl)),
)

var gambaranUmumSet = wire.NewSet(
	repository.NewGambaranUmumRepositoryImpl,
	wire.Bind(new(repository.GambaranUmumRepository), new(*repository.GambaranUmumRepositoryImpl)),
	service.NewGambaranUmumServiceImpl,
	wire.Bind(new(service.GambaranUmumService), new(*service.GambaranUmumServiceImpl)),
	controller.NewGambaranUmumControllerImpl,
	wire.Bind(new(controller.GambaranUmumController), new(*controller.GambaranUmumControllerImpl)),
)

var inovasiRekinSet = wire.NewSet(
	repository.NewInovasiRekinRepositoryImpl,
	wire.Bind(new(repository.InovasiRekinRepository), new(*repository.InovasiRekinRepositoryImpl)),
	service.NewInovasiRekinServiceImpl,
	wire.Bind(new(service.InovasiRekinService), new(*service.InovasiRekinServiceImpl)),
	controller.NewInovasiRekinControllerImpl,
	wire.Bind(new(controller.InovasiRekinController), new(*controller.InovasiRekinControllerImpl)),
)

var dasarHukumSet = wire.NewSet(
	repository.NewDasarHukumRepositoryImpl,
	wire.Bind(new(repository.DasarHukumRepository), new(*repository.DasarHukumRepositoryImpl)),
	service.NewDasarHukumServiceImpl,
	wire.Bind(new(service.DasarHukumService), new(*service.DasarHukumServiceImpl)),
	controller.NewDasarHukumControllerImpl,
	wire.Bind(new(controller.DasarHukumController), new(*controller.DasarHukumControllerImpl)),
)

var inovasiSet = wire.NewSet(
	repository.NewInovasiRepositoryImpl,
	wire.Bind(new(repository.InovasiRepository), new(*repository.InovasiRepositoryImpl)),
	service.NewInovasiServiceImpl,
	wire.Bind(new(service.InovasiService), new(*service.InovasiServiceImpl)),
	controller.NewInovasiControllerImpl,
	wire.Bind(new(controller.InovasiController), new(*controller.InovasiControllerImpl)),
)

var subKegiatanSet = wire.NewSet(
	repository.NewSubKegiatanRepositoryImpl,
	wire.Bind(new(repository.SubKegiatanRepository), new(*repository.SubKegiatanRepositoryImpl)),
	service.NewSubKegiatanServiceImpl,
	wire.Bind(new(service.SubKegiatanService), new(*service.SubKegiatanServiceImpl)),
	controller.NewSubKegiatanControllerImpl,
	wire.Bind(new(controller.SubKegiatanController), new(*controller.SubKegiatanControllerImpl)),
)

var subKegiatanTerpilihSet = wire.NewSet(
	repository.NewSubKegiatanTerpilihRepositoryImpl,
	wire.Bind(new(repository.SubKegiatanTerpilihRepository), new(*repository.SubKegiatanTerpilihRepositoryImpl)),
	service.NewSubKegiatanTerpilihServiceImpl,
	wire.Bind(new(service.SubKegiatanTerpilihService), new(*service.SubKegiatanTerpilihServiceImpl)),
	controller.NewSubKegiatanTerpilihControllerImpl,
	wire.Bind(new(controller.SubKegiatanTerpilihController), new(*controller.SubKegiatanTerpilihControllerImpl)),
)

var pohonKinerjaOpdSet = wire.NewSet(
	repository.NewPohonKinerjaRepositoryImpl,
	wire.Bind(new(repository.PohonKinerjaRepository), new(*repository.PohonKinerjaRepositoryImpl)),
	service.NewPohonKinerjaOpdServiceImpl,
	wire.Bind(new(service.PohonKinerjaOpdService), new(*service.PohonKinerjaOpdServiceImpl)),
	controller.NewPohonKinerjaOpdControllerImpl,
	wire.Bind(new(controller.PohonKinerjaOpdController), new(*controller.PohonKinerjaOpdControllerImpl)),
)

var pegawaiSet = wire.NewSet(
	repository.NewPegawaiRepositoryImpl,
	wire.Bind(new(repository.PegawaiRepository), new(*repository.PegawaiRepositoryImpl)),
	service.NewPegawaiServiceImpl,
	wire.Bind(new(service.PegawaiService), new(*service.PegawaiServiceImpl)),
	controller.NewPegawaiControllerImpl,
	wire.Bind(new(controller.PegawaiController), new(*controller.PegawaiControllerImpl)),
)

var lembagaSet = wire.NewSet(
	repository.NewLembagaRepositoryImpl,
	wire.Bind(new(repository.LembagaRepository), new(*repository.LembagaRepositoryImpl)),
	service.NewLembagaServiceImpl,
	wire.Bind(new(service.LembagaService), new(*service.LembagaServiceImpl)),
	controller.NewLembagaControllerImpl,
	wire.Bind(new(controller.LembagaController), new(*controller.LembagaControllerImpl)),
)

var jabatanSet = wire.NewSet(
	repository.NewJabatanRepositoryImpl,
	wire.Bind(new(repository.JabatanRepository), new(*repository.JabatanRepositoryImpl)),
	service.NewJabatanServiceImpl,
	wire.Bind(new(service.JabatanService), new(*service.JabatanServiceImpl)),
	controller.NewJabatanControllerImpl,
	wire.Bind(new(controller.JabatanController), new(*controller.JabatanControllerImpl)),
)

var pohonKinerjaAdminSet = wire.NewSet(

	service.NewPohonKinerjaAdminServiceImpl,
	wire.Bind(new(service.PohonKinerjaAdminService), new(*service.PohonKinerjaAdminServiceImpl)),
	controller.NewPohonKinerjaAdminControllerImpl,
	wire.Bind(new(controller.PohonKinerjaAdminController), new(*controller.PohonKinerjaAdminControllerImpl)),
)

var opdSet = wire.NewSet(
	repository.NewOpdRepositoryImpl,
	wire.Bind(new(repository.OpdRepository), new(*repository.OpdRepositoryImpl)),
	service.NewOpdServiceImpl,
	wire.Bind(new(service.OpdService), new(*service.OpdServiceImpl)),
	controller.NewOpdControllerImpl,
	wire.Bind(new(controller.OpdController), new(*controller.OpdControllerImpl)),
)

var programSet = wire.NewSet(
	repository.NewProgramRepositoryImpl,
	wire.Bind(new(repository.ProgramRepository), new(*repository.ProgramRepositoryImpl)),
	service.NewProgramServiceImpl,
	wire.Bind(new(service.ProgramService), new(*service.ProgramServiceImpl)),
	controller.NewProgramControllerImpl,
	wire.Bind(new(controller.ProgramController), new(*controller.ProgramControllerImpl)),
)

var urusanSet = wire.NewSet(
	repository.NewUrusanRepositoryImpl,
	wire.Bind(new(repository.UrusanRepository), new(*repository.UrusanRepositoryImpl)),
	service.NewUrusanServiceImpl,
	wire.Bind(new(service.UrusanService), new(*service.UrusanServiceImpl)),
	controller.NewUrusanControllerImpl,
	wire.Bind(new(controller.UrusanController), new(*controller.UrusanControllerImpl)),
)

var bidangUrusanSet = wire.NewSet(
	repository.NewBidangUrusanRepositoryImpl,
	wire.Bind(new(repository.BidangUrusanRepository), new(*repository.BidangUrusanRepositoryImpl)),
	service.NewBidangUrusanServiceImpl,
	wire.Bind(new(service.BidangUrusanService), new(*service.BidangUrusanServiceImpl)),
	controller.NewBidangUrusanControllerImpl,
	wire.Bind(new(controller.BidangUrusanController), new(*controller.BidangUrusanControllerImpl)),
)

var kegiatanSet = wire.NewSet(
	repository.NewKegiatanRepositoryImpl,
	wire.Bind(new(repository.KegiatanRepository), new(*repository.KegiatanRepositoryImpl)),
	service.NewKegiatanServiceImpl,
	wire.Bind(new(service.KegiatanService), new(*service.KegiatanServiceImpl)),
	controller.NewKegiatanControllerImpl,
	wire.Bind(new(controller.KegiatanController), new(*controller.KegiatanControllerImpl)),
)

var roleSet = wire.NewSet(
	repository.NewRoleRepositoryImpl,
	wire.Bind(new(repository.RoleRepository), new(*repository.RoleRepositoryImpl)),
	service.NewRoleServiceImpl,
	wire.Bind(new(service.RoleService), new(*service.RoleServiceImpl)),
	controller.NewRoleControllerImpl,
	wire.Bind(new(controller.RoleController), new(*controller.RoleControllerImpl)),
)

var userSet = wire.NewSet(
	repository.NewUserRepositoryImpl,
	wire.Bind(new(repository.UserRepository), new(*repository.UserRepositoryImpl)),
	service.NewUserServiceImpl,
	wire.Bind(new(service.UserService), new(*service.UserServiceImpl)),
	controller.NewUserControllerImpl,
	wire.Bind(new(controller.UserController), new(*controller.UserControllerImpl)),
)

var seederProviderSet = wire.NewSet(
	dataseeder.NewSeederImpl,
	wire.Bind(new(dataseeder.Seeder), new(*dataseeder.SeederImpl)),
	dataseeder.NewRoleSeederImpl,
	wire.Bind(new(dataseeder.RoleSeeder), new(*dataseeder.RoleSeederImpl)),
	dataseeder.NewUserSeederImpl,
	wire.Bind(new(dataseeder.UserSeeder), new(*dataseeder.UserSeederImpl)),
	dataseeder.NewPegawaiSeederImpl,
	wire.Bind(new(dataseeder.PegawaiSeeder), new(*dataseeder.PegawaiSeederImpl)),
)

var tujuanOpdSet = wire.NewSet(
	repository.NewTujuanOpdRepositoryImpl,
	wire.Bind(new(repository.TujuanOpdRepository), new(*repository.TujuanOpdRepositoryImpl)),
	service.NewTujuanOpdServiceImpl,
	wire.Bind(new(service.TujuanOpdService), new(*service.TujuanOpdServiceImpl)),
	controller.NewTujuanOpdControllerImpl,
	wire.Bind(new(controller.TujuanOpdController), new(*controller.TujuanOpdControllerImpl)),
)

var crosscuttingOpdSet = wire.NewSet(
	repository.NewCrosscuttingOpdRepositoryImpl,
	wire.Bind(new(repository.CrosscuttingOpdRepository), new(*repository.CrosscuttingOpdRepositoryImpl)),
	service.NewCrosscuttingOpdServiceImpl,
	wire.Bind(new(service.CrosscuttingOpdService), new(*service.CrosscuttingOpdServiceImpl)),
	controller.NewCrosscuttingOpdControllerImpl,
	wire.Bind(new(controller.CrosscuttingOpdController), new(*controller.CrosscuttingOpdControllerImpl)),
)

var manualIKSet = wire.NewSet(
	repository.NewManualIKRepositoryImpl,
	wire.Bind(new(repository.ManualIKRepository), new(*repository.ManualIKRepositoryImpl)),
	service.NewManualIKServiceImpl,
	wire.Bind(new(service.ManualIKService), new(*service.ManualIKServiceImpl)),
	controller.NewManualIKControllerImpl,
	wire.Bind(new(controller.ManualIKController), new(*controller.ManualIKControllerImpl)),
)

var reviewSet = wire.NewSet(
	repository.NewReviewRepositoryImpl,
	wire.Bind(new(repository.ReviewRepository), new(*repository.ReviewRepositoryImpl)),
	service.NewReviewServiceImpl,
	wire.Bind(new(service.ReviewService), new(*service.ReviewServiceImpl)),
	controller.NewReviewControllerImpl,
	wire.Bind(new(controller.ReviewController), new(*controller.ReviewControllerImpl)),
)

var pdfkakSet = wire.NewSet(
	service.NewPdfKakServiceImpl,
	wire.Bind(new(service.PdfKakService), new(*service.PdfKakServiceImpl)),
	controller.NewPdfKakControllerImpl,
	wire.Bind(new(controller.PdfKakController), new(*controller.PdfKakControllerImpl)),
)

var periodeSet = wire.NewSet(
	repository.NewPeriodeRepositoryImpl,
	wire.Bind(new(repository.PeriodeRepository), new(*repository.PeriodeRepositoryImpl)),
	service.NewPeriodeServiceImpl,
	wire.Bind(new(service.PeriodeService), new(*service.PeriodeServiceImpl)),
	controller.NewPeriodeControllerImpl,
	wire.Bind(new(controller.PeriodeController), new(*controller.PeriodeControllerImpl)),
)

var tujuanPemdaSet = wire.NewSet(
	repository.NewTujuanPemdaRepositoryImpl,
	wire.Bind(new(repository.TujuanPemdaRepository), new(*repository.TujuanPemdaRepositoryImpl)),
	service.NewTujuanPemdaServiceImpl,
	wire.Bind(new(service.TujuanPemdaService), new(*service.TujuanPemdaServiceImpl)),
	controller.NewTujuanPemdaControllerImpl,
	wire.Bind(new(controller.TujuanPemdaController), new(*controller.TujuanPemdaControllerImpl)),
)

var sasaranPemdaSet = wire.NewSet(
	repository.NewSasaranPemdaRepositoryImpl,
	wire.Bind(new(repository.SasaranPemdaRepository), new(*repository.SasaranPemdaRepositoryImpl)),
	service.NewSasaranPemdaServiceImpl,
	wire.Bind(new(service.SasaranPemdaService), new(*service.SasaranPemdaServiceImpl)),
	controller.NewSasaranPemdaControllerImpl,
	wire.Bind(new(controller.SasaranPemdaController), new(*controller.SasaranPemdaControllerImpl)),
)

var permasalahanRekinSet = wire.NewSet(
	repository.NewPermasalahanRekinRepositoryImpl,
	wire.Bind(new(repository.PermasalahanRekinRepository), new(*repository.PermasalahanRekinRepositoryImpl)),
	service.NewPermasalahanRekinServiceImpl,
	wire.Bind(new(service.PermasalahanRekinService), new(*service.PermasalahanRekinServiceImpl)),
	controller.NewPermasalahanRekinControllerImpl,
	wire.Bind(new(controller.PermasalahanRekinController), new(*controller.PermasalahanRekinControllerImpl)),
)

var ikuSet = wire.NewSet(
	repository.NewIkuRepositoryImpl,
	wire.Bind(new(repository.IkuRepository), new(*repository.IkuRepositoryImpl)),
	service.NewIkuServiceImpl,
	wire.Bind(new(service.IkuService), new(*service.IkuServiceImpl)),
	controller.NewIkuControllerImpl,
	wire.Bind(new(controller.IkuController), new(*controller.IkuControllerImpl)),
)

var sasaranOpdSet = wire.NewSet(
	repository.NewSasaranOpdRepositoryImpl,
	wire.Bind(new(repository.SasaranOpdRepository), new(*repository.SasaranOpdRepositoryImpl)),
	service.NewSasaranOpdServiceImpl,
	wire.Bind(new(service.SasaranOpdService), new(*service.SasaranOpdServiceImpl)),
	controller.NewSasaranOpdControllerImpl,
	wire.Bind(new(controller.SasaranOpdController), new(*controller.SasaranOpdControllerImpl)),
)

var visiPemdaSet = wire.NewSet(
	repository.NewVisiPemdaRepositoryImpl,
	wire.Bind(new(repository.VisiPemdaRepository), new(*repository.VisiPemdaRepositoryImpl)),
	service.NewVisiPemdaServiceImpl,
	wire.Bind(new(service.VisiPemdaService), new(*service.VisiPemdaServiceImpl)),
	controller.NewVisiPemdaControllerImpl,
	wire.Bind(new(controller.VisiPemdaController), new(*controller.VisiPemdaControllerImpl)),
)

var misiPemdaSet = wire.NewSet(
	repository.NewMisiPemdaRepositoryImpl,
	wire.Bind(new(repository.MisiPemdaRepository), new(*repository.MisiPemdaRepositoryImpl)),
	service.NewMisiPemdaServiceImpl,
	wire.Bind(new(service.MisiPemdaService), new(*service.MisiPemdaServiceImpl)),
	controller.NewMisiPemdaControllerImpl,
	wire.Bind(new(controller.MisiPemdaController), new(*controller.MisiPemdaControllerImpl)),
)

var matrixRenstraSet = wire.NewSet(
	repository.NewMatrixRenstraRepositoryImpl,
	wire.Bind(new(repository.MatrixRenstraRepository), new(*repository.MatrixRenstraRepositoryImpl)),
	service.NewMatrixRenstraServiceImpl,
	wire.Bind(new(service.MatrixRenstraService), new(*service.MatrixRenstraServiceImpl)),
	controller.NewMatrixRenstraControllerImpl,
	wire.Bind(new(controller.MatrixRenstraController), new(*controller.MatrixRenstraControllerImpl)),
)

var outcomeMatrixSet = wire.NewSet(
	repository.NewOutcomeMatrixRepositoryImpl,
	wire.Bind(new(repository.OutcomeMatrixRepository), new(*repository.OutcomeMatrixRepositoryImpl)),
	service.NewOutcomeMatrixServiceImpl,
	wire.Bind(new(service.OutcomeMatrixService), new(*service.OutcomeMatrixServiceImpl)),
	controller.NewOutcomeMatrixControllerImpl,
	wire.Bind(new(controller.OutcomeMatrixController), new(*controller.OutcomeMatrixControllerImpl)),
)

var cascadingOpdSet = wire.NewSet(
	repository.NewCascadingOpdRepositoryImpl,
	wire.Bind(new(repository.CascadingOpdRepository), new(*repository.CascadingOpdRepositoryImpl)),
	service.NewCascadingOpdServiceImpl,
	wire.Bind(new(service.CascadingOpdService), new(*service.CascadingOpdServiceImpl)),
	controller.NewCascadingOpdControllerImpl,
	wire.Bind(new(controller.CascadingOpdController), new(*controller.CascadingOpdControllerImpl)),
)

var rincianBelanjaSet = wire.NewSet(
	repository.NewRincianBelanjaRepositoryImpl,
	wire.Bind(new(repository.RincianBelanjaRepository), new(*repository.RincianBelanjaRepositoryImpl)),
	service.NewRincianBelanjaServiceImpl,
	wire.Bind(new(service.RincianBelanjaService), new(*service.RincianBelanjaServiceImpl)),
	controller.NewRincianBelanjaControllerImpl,
	wire.Bind(new(controller.RincianBelanjaController), new(*controller.RincianBelanjaControllerImpl)),
)

var kelompokAnggaranSet = wire.NewSet(
	repository.NewKelompokAnggaranRepositoryImpl,
	wire.Bind(new(repository.KelompokAnggaranRepository), new(*repository.KelompokAnggaranRepositoryImpl)),
	service.NewKelompokAnggaranServiceImpl,
	wire.Bind(new(service.KelompokAnggaranService), new(*service.KelompokAnggaranServiceImpl)),
	controller.NewKelompokAnggaranControllerImpl,
	wire.Bind(new(controller.KelompokAnggaranController), new(*controller.KelompokAnggaranControllerImpl)),
)

var isustrategisSet = wire.NewSet(
	// repository.NewCSFRepositoryImpl,
	service.NewCSFService,
	controller.NewCSFControllerImpl,
)

var programUnggulanSet = wire.NewSet(
	repository.NewProgramUnggulanRepositoryImpl,
	wire.Bind(new(repository.ProgramUnggulanRepository), new(*repository.ProgramUnggulanRepositoryImpl)),
	service.NewProgramUnggulanServiceImpl,
	wire.Bind(new(service.ProgramUnggulanService), new(*service.ProgramUnggulanServiceImpl)),
	controller.NewProgramUnggulanControllerImpl,
	wire.Bind(new(controller.ProgramUnggulanController), new(*controller.ProgramUnggulanControllerImpl)),
)

var matrixRenjaSet = wire.NewSet(
	repository.NewMatrixRenjaRepositoryImpl,
	wire.Bind(new(repository.MatrixRenjaRepository), new(*repository.MatrixRenjaRepositoryImpl)),
	service.NewMatrixRenjaServiceImpl,
	wire.Bind(new(service.MatrixRenjaService), new(*service.MatrixRenjaServiceImpl)),
	controller.NewMatrixRenjaControllerImpl,
	wire.Bind(new(controller.MatrixRenjaController), new(*controller.MatrixRenjaControllerImpl)),
)

var dataMasterSet = wire.NewSet(
	repository.NewDataMasterRepositoryImpl,
	wire.Bind(new(repository.DataMasterRepository), new(*repository.DataMasterRepositoryImpl)),
	service.NewDataMasterServiceImpl,
	wire.Bind(new(service.DataMasterService), new(*service.DataMasterServiceImpl)),
	controller.NewDataMasterControllerImpl,
	wire.Bind(new(controller.DataMasterController), new(*controller.DataMasterControllerImpl)),
)

var pkOpdSet = wire.NewSet(
	repository.NewPkRepositoryImpl,
	wire.Bind(new(repository.PkRepository), new(*repository.PkRepositoryImpl)),
	service.NewPkServiceImpl,
	wire.Bind(new(service.PkService), new(*service.PkServiceImpl)),
	controller.NewPkControllerImpl,
	wire.Bind(new(controller.PkController), new(*controller.PkControllerImpl)),
)

var pptkSet = wire.NewSet(
	repository.NewPptkRepositoryImpl,
	wire.Bind(new(repository.PptkRepository), new(*repository.PptkRepositoryImpl)),
	service.NewPptkServiceImpl,
	wire.Bind(new(service.PptkService), new(*service.PptkServiceImpl)),
	controller.NewPptkControllerImpl,
	wire.Bind(new(controller.PptkController), new(*controller.PptkControllerImpl)),
)

var strategicArahKebijakanPemdaSet = wire.NewSet(
	repository.NewCSFRepositoryImpl,
	wire.Bind(new(repository.CSFRepository), new(*repository.CSFRepositoryImpl)),
	service.NewStrategicArahKebijakanPemdaServiceImpl,
	wire.Bind(new(service.StrategicArahKebijakanPemdaService), new(*service.StrategicArahKebijakanPemdaServiceImpl)),
	controller.NewStrategicArahKebijakanPemdaControllerImpl,
	wire.Bind(new(controller.StrategicArahKebijakanPemdaController), new(*controller.StrategicArahKebijakanPemdaControllerImpl)),
)
var programPrioritasPusatSet = wire.NewSet(
	repository.NewProgramPrioritasPusatRepositoryImpl,
	wire.Bind(new(repository.ProgramPrioritasPusatRepository), new(*repository.ProgramPrioritasPusatRepositoryImpl)),
	service.NewProgramPrioritasPusatServiceImpl,
	wire.Bind(new(service.ProgramPrioritasPusatService), new(*service.ProgramPrioritasPusatServiceImpl)),
	controller.NewProgramPrioritasPusatControllerImpl,
	wire.Bind(new(controller.ProgramPrioritasPusatController), new(*controller.ProgramPrioritasPusatControllerImpl)),
)

var strukturOrganisasiSet = wire.NewSet(
	repository.NewStrukturOrganisasiRepositoryImpl,
	wire.Bind(new(repository.StrukturOrganisasiRepository), new(*repository.StrukturOrganisasiRepositoryImpl)),
)

var jabatanPegawaiSet = wire.NewSet(
	repository.NewJabatanPegawaiRepositoryImpl,
	wire.Bind(new(repository.JabatanPegawaiRepository), new(*repository.JabatanPegawaiRepositoryImpl)),
)

var cloneRecordSet = wire.NewSet(
	repository.NewCloneRecordRepositoryImpl,
	wire.Bind(new(repository.CloneRecordRepository), new(*repository.CloneRecordRepositoryImpl)),
)

var indikatorSet = wire.NewSet(
	repository.NewIkmRepositoryImpl,
	wire.Bind(new(repository.IkmRepository), new(*repository.IkmRepositoryImpl)),
	service.NewIkmServiceImpl,
	wire.Bind(new(service.IkmService), new(*service.IkmServiceImpl)),
	controller.NewIndikatorControllerImpl,
	wire.Bind(new(controller.IndikatorController), new(*controller.IndikatorControllerImpl)),
)

var lockDataRepository = wire.NewSet(
	repository.NewLockDataRepositoryImpl,
	wire.Bind(new(repository.LockDataRepository), new(*repository.LockDataRepositoryImpl)),
)

var lockDataPemdaRepository = wire.NewSet(
	repository.NewLockDataPemdaRepositoryImpl,
	wire.Bind(new(repository.LockDataPemdaRepository), new(*repository.LockDataPemdaRepositoryImpl)),
)

var rencanaAksiOpdSet = wire.NewSet(
	repository.NewRencanaAksiOpdRepositoryImpl,
	wire.Bind(new(repository.RencanaAksiOpdRepository), new(*repository.RencanaAksiOpdRepositoryImpl)),
	service.NewRencanaAksiOpdServiceImpl,
	wire.Bind(new(service.RencanaAksiOpdService), new(*service.RencanaAksiOpdServiceImpl)),
	controller.NewRencanaAksiOpdControllerImpl,
	wire.Bind(new(controller.RencanaAksiOpdController), new(*controller.RencanaAksiOpdControllerImpl)),
)

var lockRenaksiOpdSet = wire.NewSet(
	repository.NewLockRenaksiOpdRepositoryImpl,
	wire.Bind(new(repository.LockRenaksiOpdRepository), new(*repository.LockRenaksiOpdRepositoryImpl)),
	service.NewLockRenaksiOpdServiceImpl,
	wire.Bind(new(service.LockRenaksiOpdService), new(*service.LockRenaksiOpdServiceImpl)),
	controller.NewLockRenaksiOpdControllerImpl,
	wire.Bind(new(controller.LockRenaksiOpdController), new(*controller.LockRenaksiOpdControllerImpl)),
)

var ikkSet = wire.NewSet(
	repository.NewIkkRepositoryImpl,
	wire.Bind(new(repository.IkkRepository), new(*repository.IkkRepositoryImpl)),
	service.NewIkkServiceImpl,
	wire.Bind(new(service.IkkService), new(*service.IkkServiceImpl)),
	controller.NewIkkControllerImpl,
	wire.Bind(new(controller.IkkController), new(*controller.IkkControllerImpl)),
)

var ikdSet = wire.NewSet(
	repository.NewIkdRepositoryImpl,
	wire.Bind(new(repository.IkdRepository), new(*repository.IkdRepositoryImpl)),
	service.NewIkdServiceImpl,
	wire.Bind(new(service.IkdService), new(*service.IkdServiceImpl)),
	controller.NewIkdControllerImpl,
	wire.Bind(new(controller.IkdController), new(*controller.IkdControllerImpl)),
)

var isuRegionalSet = wire.NewSet(
	repository.NewIsuRegionalRepositoryImpl,
	wire.Bind(new(repository.IsuRegionalRepository), new(*repository.IsuRegionalRepositoryImpl)),
	service.NewIsuRegionalServiceImpl,
	wire.Bind(new(service.IsuRegionalService), new(*service.IsuRegionalServiceImpl)),
	controller.NewIsuRegionalControllerImpl,
	wire.Bind(new(controller.IsuRegionalController), new(*controller.IsuRegionalControllerImpl)),
)

var isuNasionalSet = wire.NewSet(
	repository.NewIsuNasionalRepositoryImpl,
	wire.Bind(new(repository.IsuNasionalRepository), new(*repository.IsuNasionalRepositoryImpl)),
	service.NewIsuNasionalServiceImpl,
	wire.Bind(new(service.IsuNasionalService), new(*service.IsuNasionalServiceImpl)),
	controller.NewIsuNasionalControllerImpl,
	wire.Bind(new(controller.IsuNasionalController), new(*controller.IsuNasionalControllerImpl)),
)

var isuGlobalSet = wire.NewSet(
	repository.NewIsuGlobalRepositoryImpl,
	wire.Bind(new(repository.IsuGlobalRepository), new(*repository.IsuGlobalRepositoryImpl)),
	service.NewIsuGlobalServiceImpl,
	wire.Bind(new(service.IsuGlobalService), new(*service.IsuGlobalServiceImpl)),
	controller.NewIsuGlobalControllerImpl,
	wire.Bind(new(controller.IsuGlobalController), new(*controller.IsuGlobalControllerImpl)),
)

var isuKlhsSet = wire.NewSet(
	repository.NewIsuKlhsRepositoryImpl,
	wire.Bind(new(repository.IsuKlhsRepository), new(*repository.IsuKlhsRepositoryImpl)),
	service.NewIsuKlhsServiceImpl,
	wire.Bind(new(service.IsuKlhsService), new(*service.IsuKlhsServiceImpl)),
	controller.NewIsuKlhsControllerImpl,
	wire.Bind(new(controller.IsuKlhsController), new(*controller.IsuKlhsControllerImpl)),
)

// var strategicArahPemdaSet = wire.NewSet(
// 	service.NewStrategicArahKebijakanPemdaServiceImpl,
// 	wire.Bind(new(service.StrategicArahKebijakanPemdaService), new(*service.StrategicArahKebijakanPemdaServiceImpl)),
// 	controller.NewStrategicArahKebijakanPemdaControllerImpl,
// 	wire.Bind(new(controller.StrategicArahKebijakanPemdaController), new(*controller.StrategicArahKebijakanPemdaControllerImpl)),
// )

var isuStrategicClientSet = wire.NewSet(
	internal.NewIsuStrategicClient,
	wire.Bind(
		new(internal.IsustrategicClient),
		new(*internal.IsustrategicClientImpl),
	),
)

var penetapanClientSet = wire.NewSet(
	internal.NewPenetapanClient,
	wire.Bind(
		new(internal.PenetapanClient),
		new(*internal.PenetapanClientImpl),
	),
)

var ppdSet = wire.NewSet(
	repository.NewPpdRepositoryImpl,
	wire.Bind(
		new(repository.PpdRepository),
		new(*repository.PpdRepositoryImpl),
	),
	service.NewPpdServiceImpl,
	wire.Bind(
		new(service.PpdService),
		new(*service.PpdServiceImpl),
	),
	controller.NewPpdControllerImpl,
	wire.Bind(
		new(controller.PpdController),
		new(*controller.PpdControllerImpl),
	),
)

var nspkSet = wire.NewSet(
	repository.NewNspkRepositoryImpl,
	wire.Bind(
		new(repository.NspkRepository),
		new(*repository.NspkRepositoryImpl),
	),
	service.NewNspkServiceImpl,
	wire.Bind(
		new(service.NspkService),
		new(*service.NspkServiceImpl),
	),
	controller.NewNspkControllerImpl,
	wire.Bind(
		new(controller.NspkController),
		new(*controller.NspkControllerImpl),
	),
)

var jenisinovasiSet = wire.NewSet(
	repository.NewJenisInovasiRepositoryImpl,
	wire.Bind(
		new(repository.JenisInovasiRepository),
		new(*repository.JenisInovasiRepositoryImpl),
	),
	service.NewJenisInovasiServiceImpl,
	wire.Bind(
		new(service.JenisInovasiService),
		new(*service.JenisInovasiServiceImpl),
	),
	controller.NewJenisInovasiControllerImpl,
	wire.Bind(
		new(controller.JenisInovasiController),
		new(*controller.JenisInovasiControllerImpl),
	),
)

var nspkOpdSet = wire.NewSet(
	repository.NewNspkOpdRepositoryImpl,
	wire.Bind(
		new(repository.NspkOpdRepository),
		new(*repository.NspkOpdRepositoryImpl),
	),
	service.NewNspkOpdServiceImpl,
	wire.Bind(
		new(service.NspkOpdService),
		new(*service.NspkOpdServiceImpl),
	),
	controller.NewNspkOpdControllerImpl,
	wire.Bind(
		new(controller.NspkOpdController),
		new(*controller.NspkOpdControllerImpl),
	),
)

var arahKebijakanSet = wire.NewSet(
	repository.NewArahKebijakanRepositoryImpl,
	wire.Bind(
		new(repository.ArahKebijakanRepository),
		new(*repository.ArahKebijakanRepositoryImpl),
	),
	service.NewArahKebijakanServiceImpl,
	wire.Bind(
		new(service.ArahKebijakanService),
		new(*service.ArahKebijakanServiceImpl),
	),
	controller.NewArahKebijakanControllerImpl,
	wire.Bind(
		new(controller.ArahKebijakanController),
		new(*controller.ArahKebijakanControllerImpl),
	),
)

var targetProgramKegiatanSet = wire.NewSet(
	repository.NewTargetProgramKegiatanRepositoryImpl,
	wire.Bind(
		new(repository.TargetProgramKegiatanRepository),
		new(*repository.TargetProgramKegiatanRepositoryImpl),
	),
	service.NewTargetProgramKegiatanServiceImpl,
	wire.Bind(
		new(service.TargetProgramKegiatanService),
		new(*service.TargetProgramKegiatanServiceImpl),
	),
	controller.NewTargetProgramKegiatanControllerImpl,
	wire.Bind(
		new(controller.TargetProgramKegiatanController),
		new(*controller.TargetProgramKegiatanControllerImpl),
	),
)

func ProvideHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
	}
}

var httpClientSet = wire.NewSet(
	ProvideHTTPClient,
)

func InitializeServer() *http.Server {

	wire.Build(
		app.GetConnection,
		app.GetRedisClient,
		wire.Value([]validator.Option{}),
		validator.New,
		rencanaKinerjaSet,
		rencanaAksiSet,
		pelaksanaanRencanaAksiSet,
		usulanMusrebangSet,
		usulanMandatoriSet,
		usulanPokokPikiranSet,
		usulanInisiatifSet,
		usulanTerpilihSet,
		gambaranUmumSet,
		dasarHukumSet,
		inovasiSet,
		subKegiatanSet,
		subKegiatanTerpilihSet,
		pohonKinerjaOpdSet,
		pegawaiSet,
		lembagaSet,
		jabatanSet,
		pohonKinerjaAdminSet,
		opdSet,
		programSet,
		urusanSet,
		bidangUrusanSet,
		kegiatanSet,
		roleSet,
		userSet,
		tujuanOpdSet,
		crosscuttingOpdSet,
		manualIKSet,
		reviewSet,
		pdfkakSet,
		periodeSet,
		tujuanPemdaSet,
		sasaranPemdaSet,
		permasalahanRekinSet,
		ikuSet,
		sasaranOpdSet,
		visiPemdaSet,
		misiPemdaSet,
		matrixRenstraSet,
		outcomeMatrixSet,
		cascadingOpdSet,
		rincianBelanjaSet,
		kelompokAnggaranSet,
		isustrategisSet,
		programUnggulanSet,
		matrixRenjaSet,
		dataMasterSet,
		pkOpdSet,
		pptkSet,
		strategicArahKebijakanPemdaSet,
		programPrioritasPusatSet,
		strukturOrganisasiSet,
		jabatanPegawaiSet,
		cloneRecordSet,
		indikatorSet,
		lockDataRepository,
		lockDataPemdaRepository,
		rencanaAksiOpdSet,
		lockRenaksiOpdSet,
		ikkSet,
		ikdSet,
		isuRegionalSet,
		isuNasionalSet,
		isuGlobalSet,
		isuKlhsSet,
		// strategicArahPemdaSet,
		isuStrategicClientSet,
		penetapanClientSet,
		ppdSet,
		nspkSet,
		jenisinovasiSet,
		inovasiRekinSet,
		nspkOpdSet,
		arahKebijakanSet,
		targetProgramKegiatanSet,
		httpClientSet,
		app.NewRouter,
		wire.Bind(new(http.Handler), new(*httprouter.Router)),
		middleware.NewAuthMiddleware,
		NewServer,
	)

	return nil
}

func InitializeSeeder() dataseeder.Seeder {
	wire.Build(
		app.GetConnection,
		roleSet,
		userSet,
		pegawaiSet,
		seederProviderSet,
	)
	return nil
}
