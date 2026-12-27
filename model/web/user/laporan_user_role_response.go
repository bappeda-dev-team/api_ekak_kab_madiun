package user

type LaporanUserRoleResponse struct {
	KodeOpd   string                   `json:"kode_opd"`
	TotalUser int                      `json:"total_user"`
	Roles     []JumlahPenggunaResponse `json:"roles"`
}

type JumlahPenggunaResponse struct {
	IdRole         int    `json:"role_id"`
	Role           string `json:"role"`
	JumlahPengguna int    `json:"jumlah_pengguna"`
}
