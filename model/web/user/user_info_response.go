package user

import "time"

// TODO: jadikan profile user / pegawai
type UserInfoResponse struct {
	Id                     int        `json:"id,omitempty"`
	Nip                    string     `json:"nip"`
	Nama                   string     `json:"nama,omitempty"`
	KodeOpd                string     `json:"kode_opd,omitempty"`
	NamaOpd                string     `json:"nama_opd,omitempty"`
	Email                  string     `json:"email,omitempty"`
	IsActive               bool       `json:"is_active"`
	PasswordUpdatedAt      *time.Time `json:"password_udpated_at"`
	PasswordChangeRequired bool       `json:"password_change_required"`
}
