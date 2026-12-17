package tests

import (
	"testing"

	"webtyp.com/access"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/rbac"
	"webtyp.com/router"
)

func TestAssign_CreatesUserAndLists(t *testing.T) {
	m, authMod, _ := newEnv(t, model.AssuranceSingleFactor)
	m.SaveRole("", access.RoleRecord{Code: "recep", Name: "Recepción"})

	a, err := m.AssignByEmail("", "luz@x.cl", "recep")
	if err != nil {
		t.Fatal(err)
	}

	u, _ := authMod.UserByEmail("luz@x.cl")
	expectedId := "recep:" + u.Id
	if a.Id != expectedId {
		t.Errorf("expected id %s, got %s", expectedId, a.Id)
	}

	assignments, err := m.ListAssignments("", "", 500)
	if err != nil {
		t.Fatal(err)
	}
	if len(assignments) != 1 {
		t.Fatalf("expected 1 assignment, got %d", len(assignments))
	}
	if assignments[0].Email != "luz@x.cl" {
		t.Errorf("expected email luz@x.cl, got %s", assignments[0].Email)
	}
}

func TestAssign_UnknownRole(t *testing.T) {
	m, _, _ := newEnv(t, model.AssuranceSingleFactor)

	_, err := m.AssignByEmail("", "luz@x.cl", "nope")
	if !rbac.IsRoleNotFound(err) {
		t.Errorf("expected IsRoleNotFound, got %v", err)
	}
}

func TestRevoke_BadID(t *testing.T) {
	m, _, _ := newEnv(t, model.AssuranceSingleFactor)
	err := m.Revoke("", "only-one-part")
	if err != access.ErrAssignmentID {
		t.Errorf("expected ErrAssignmentID, got %v", err)
	}
}

func TestAssignment_CreateThroughCrudAndList(t *testing.T) {
	m, authMod, _ := newEnv(t, model.AssuranceSingleFactor)
	if err := m.SaveRole("", access.RoleRecord{Code: "recep", Name: "Recepción"}); err != nil {
		t.Fatalf("SaveRole: %v", err)
	}
	admin, _ := authMod.CreateUser("", "Admin", "")
	staff, _ := authMod.CreateUser("", "Staff One", "")

	caller := crud.LoopbackActingAs(nil, admin.Id, m)
	var callErr error
	caller.Call(
		router.Operation{Module: access.ModelName, Entity: access.AssignmentModel.Name, Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{&access.Assignment{UserId: staff.Id, RoleCode: "recep"}}},
		nil,
		func(err error) { callErr = err },
	)
	if callErr != nil {
		t.Fatalf("create access_assignment: %v", callErr)
	}

	var list access.AssignmentList
	caller.Call(
		router.Operation{Module: access.ModelName, Entity: access.AssignmentModel.Name, Action: model.Read},
		&crud.ReadArgs{Filter: &access.Assignment{}},
		&list,
		func(err error) { callErr = err },
	)
	if callErr != nil {
		t.Fatalf("read access_assignment: %v", callErr)
	}
	if len(list) != 1 || list[0].RoleCode != "recep" {
		t.Fatalf("got %+v, want 1 assignment with role_code recep", list)
	}
}
