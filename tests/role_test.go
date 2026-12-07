package tests

import (
	"strings"
	"testing"

	"webtyp.com/access"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/router"
)

// Two roles in one request are refused: a role is saved one at a time.
func TestRole_BatchRejected(t *testing.T) {
	m, _, _ := newEnv(t, model.AssuranceSingleFactor)
	caller := crud.LoopbackActingAs(nil, "u1", m)
	op := router.Operation{Module: access.ModelName, Entity: access.RoleRecordModel.Name, Action: model.Create}

	var err error
	caller.Call(op, &crud.CreateArgs{Records: []model.Model{
		&access.RoleRecord{Code: "front", Name: "Front desk"},
		&access.RoleRecord{Code: "back", Name: "Back office"},
	}}, nil, func(e error) { err = e })

	if err == nil || !strings.Contains(err.Error(), string(crud.ErrBatchNotAtomic)) {
		t.Fatalf("err = %v, want %q", err, crud.ErrBatchNotAtomic)
	}
}
