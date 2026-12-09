package middleware

import (
	"context"
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/web"
	"log"
	"net/http"
	"strings"
)

type AuthMiddleware struct {
	Handler http.Handler
}

func NewAuthMiddleware(handler http.Handler) *AuthMiddleware {
	return &AuthMiddleware{Handler: handler}
}

func (middleware *AuthMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	publicPaths := []struct {
		path    string
		pattern string
	}{
		{"/user/login", "^/user/login$"},
		{"/swagger/*", "^/swagger/.*$"},
		{"/api/pokin_opd/findall/", "^/api/pokin_opd/findall/[^/]+/[^/]+$"},
		{"/api/pokin_pemda/subtematik/", "^/api/pokin_pemda/subtematik/[^/]+$"},
		{"/pohon_kinerja/pokin_atasan/", "^/pohon_kinerja/pokin_atasan/[^/]+$"},
		{"/rekin/atasan/", "^/rekin/atasan/[^/]+$"},
		{"/api_internal/rencana_kinerja/findall", "^/api_internal/rencana_kinerja/findall$"},
		{"/tujuan_opd/penetapan", "^/tujuan_opd/penetapan$"},
		{"/sasaran_opd/penetapan", "^/sasaran_opd/penetapan$"},
		{"/matrix_renja/penetapan", "^/matrix_renja/penetapan$"},
		{"/pk/penetapan", "^/pk/penetapan$"},
		{"/pohon_kinerja/cetak/", "^/pohon_kinerja/cetak/[^/]+$"},
		{"/pohon_kinerja_opd/cetak/", "^/pohon_kinerja_opd/cetak/[^/]+$"},
		{"/ppd/find-by-ids", "^/ppd/find-by-ids$"},
		{"/isu-klhs/find-by-ids", "^/isu-klhs/find-by-ids$"},
		{"/isu-global/find-by-ids", "^/isu-global/find-by-ids$"},
		{"/isu-nasional/find-by-ids", "^/isu-nasional/find-by-ids$"},
		{"/isu-regional/find-by-ids", "^/isu-regional/find-by-ids$"},
		{"/lock-renaksi-opd/lock", "^/lock-renaksi-opd/lock$"},
		{"/bidang_urusan/findall", "^/bidang_urusan/findall$"},
		{"/rencana_aksi/findall/", "^/rencana_aksi/findall/[^/]+$"},
		{"/rencana_aksi/pegawai/", "^/rencana_aksi/pegawai/[^/]+$"},
		{"/rencan_aksi/rekin/", "^/rencana_aksi/rekin/[^/]+$"},
		{"/detail-rencana_aksi/", "^/detail-rencana_aksi/[^/]+$"},
		{"/manual_ik/pegawai/", "^/manual_ik/pegawai/[^/]+$"},
		{"/manual_ik/rekin/", "^/manual_ik/rekin/[^/]+$"},
		{"/get_rencana_kinerja/pegawai", "^/get_rencana_kinerja/pegawai$"},
		{"/sasaran_opd/renstra", "^/sasaran_opd/renstra$"},
		{"/sasaran_pemda/v2/penetapan", "^/sasaran_pemda/v2/penetapan$"},
		{"/tujuan_opd/renstra", "^/tujuan_opd/renstra$"},
		{"/tujuan_pemda/penetapan", "^/tujuan_pemda/penetapan$"},
		{"/tujuan_pemda/findall_with_pokin/:tahun_awal/:tahun_akhir/:jenis_periode", "^/tujuan_pemda/findall_with_pokin/[^/]+/[^/]+/[^/]+$"},
		{"/sasaran_pemda/findall/tahun_awal/:tahun_awal/tahun_akhir/:tahun_akhir/jenis_periode/:jenis_periode", "^/sasaran_pemda/findall/tahun_awal/[0-9]{4}/tahun_akhir/[0-9]{4}/jenis_periode/[^/]+$"},
	}

	currentPath := request.URL.Path
	for _, route := range publicPaths {
		if strings.HasPrefix(currentPath, route.path) || helper.MatchPattern(currentPath, route.pattern) {
			middleware.Handler.ServeHTTP(writer, request)
			return
		}
	}

	tokenString := request.Header.Get("Authorization")
	if tokenString == "" {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusUnauthorized)

		webResponse := web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "UNAUTHORIZED",
			Data:   "Token tidak ditemukan",
		}

		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	claims, err := helper.ValidateJWT(tokenString)
	if err != nil {
		log.Printf("ERROR %v", err)
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusUnauthorized)

		webResponse := web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "UNAUTHORIZED",
			Data:   "Token tidak valid",
		}

		helper.WriteToResponseBody(writer, webResponse)
		return
	}

	ctx := context.WithValue(request.Context(), helper.UserInfoKey, claims)
	request = request.WithContext(ctx)

	middleware.Handler.ServeHTTP(writer, request)
}
