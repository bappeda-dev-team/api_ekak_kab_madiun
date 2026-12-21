package policy

import "strings"

const (
	RoleModeAssignment = "assignment"
	RoleModePegawai    = "pegawai"
)

func IsPegawaiRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "level_1",
		"level_2",
		"level_3",
		"level_4":
		return true
	default:
		return false
	}
}

func IsAdminRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin_kecamatan",
		"admin_opd",
		"reviewer":
		return true
	default:
		return false
	}
}

func IsRoleAssignable(role string) bool {
	return IsPegawaiRole(role) || IsAdminRole(role)
}
