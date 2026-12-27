package service

import (
	"context"
	"database/sql"
	"ekak_kabupaten_madiun/helper"
	"ekak_kabupaten_madiun/model/domain"
	"ekak_kabupaten_madiun/model/web/user"
	"ekak_kabupaten_madiun/policy"
	"ekak_kabupaten_madiun/repository"
	"sort"
)

type RoleServiceImpl struct {
	RoleRepository repository.RoleRepository
	DB             *sql.DB
}

func NewRoleServiceImpl(roleRepository repository.RoleRepository, DB *sql.DB) *RoleServiceImpl {
	return &RoleServiceImpl{
		RoleRepository: roleRepository,
		DB:             DB,
	}
}

func (service *RoleServiceImpl) Create(ctx context.Context, request user.RoleCreateRequest) (user.RoleResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return user.RoleResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	role := domain.Roles{
		Role: request.Role,
	}

	roleResponse, err := service.RoleRepository.Create(ctx, tx, role)
	if err != nil {
		return user.RoleResponse{}, err
	}
	return user.RoleResponse{
		Id:   roleResponse.Id,
		Role: roleResponse.Role,
	}, nil
}

func (service *RoleServiceImpl) Update(ctx context.Context, request user.RoleUpdateRequest) (user.RoleResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return user.RoleResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	role := domain.Roles{
		Id:   request.Id,
		Role: request.Role,
	}

	roleResponse, err := service.RoleRepository.Update(ctx, tx, role)
	if err != nil {
		return user.RoleResponse{}, err
	}
	return user.RoleResponse{
		Id:   roleResponse.Id,
		Role: roleResponse.Role,
	}, nil
}

func (service *RoleServiceImpl) Delete(ctx context.Context, id int) error {
	tx, err := service.DB.Begin()
	if err != nil {
		return err
	}
	defer helper.CommitOrRollback(tx)

	err = service.RoleRepository.Delete(ctx, tx, id)
	if err != nil {
		return err
	}
	return nil
}

func (service *RoleServiceImpl) FindById(ctx context.Context, id int) (user.RoleResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return user.RoleResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	role, err := service.RoleRepository.FindById(ctx, tx, id)
	if err != nil {
		return user.RoleResponse{}, err
	}
	return user.RoleResponse{
		Id:   role.Id,
		Role: role.Role,
	}, nil
}

func (service *RoleServiceImpl) FindAll(ctx context.Context, mode string) ([]user.RoleResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return []user.RoleResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	roles, err := service.RoleRepository.FindAll(ctx, tx)
	if err != nil {
		return []user.RoleResponse{}, err
	}

	var roleResponses []user.RoleResponse

	for _, role := range roles {
		var allowed bool

		switch mode {
		case policy.RoleModeAssignment:
			allowed = policy.IsRoleAssignable(role.Role)

		case policy.RoleModePegawai:
			allowed = policy.IsPegawaiRole(role.Role)
		}

		if !allowed {
			continue
		}

		roleResponses = append(roleResponses, user.RoleResponse{
			Id:   role.Id,
			Role: role.Role,
		})
	}
	return roleResponses, nil
}

func (service *RoleServiceImpl) LaporanRole(ctx context.Context, kodeOpd string) (user.LaporanUserRoleResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return user.LaporanUserRoleResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	roles, err := service.RoleRepository.JumlahPenggunaByKodeOpd(ctx, tx, kodeOpd)
	if err != nil {
		return user.LaporanUserRoleResponse{}, err
	}

	var jumlahPengguna []user.JumlahPenggunaResponse
	var totalJumlahPengguna int

	for _, role := range roles {
		// var allowed bool

		allowed := policy.IsPegawaiRole(role.Role)

		if !allowed {
			continue
		}

		jumlahPengguna = append(jumlahPengguna, user.JumlahPenggunaResponse{
			IdRole:         role.Id,
			Role:           role.Role,
			JumlahPengguna: role.JumlahPengguna,
		})
		totalJumlahPengguna += role.JumlahPengguna
	}

	sort.Slice(jumlahPengguna, func(i, j int) bool {
		return jumlahPengguna[i].Role < jumlahPengguna[j].Role

	})

	roleResponses := user.LaporanUserRoleResponse{
		KodeOpd:   kodeOpd,
		TotalUser: totalJumlahPengguna,
		Roles:     jumlahPengguna,
	}

	return roleResponses, nil
}
