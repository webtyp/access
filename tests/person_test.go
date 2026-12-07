package tests

import (
	"strings"
	"testing"

	"webtyp.com/access"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/router"
)

// The people list is read-only: creating a person through access is not an operation.
func TestPerson_ReadOnly(t *testing.T) {
	m, _, _ := newEnv(t, model.AssuranceSingleFactor)
	caller := crud.LoopbackActingAs(nil, "u1", m)
	op := router.Operation{Module: access.ModelName, Entity: access.PersonModel.Name, Action: model.Create}

	var err error
	caller.Call(op, &crud.CreateArgs{Records: []model.Model{&access.Person{}}}, nil, func(e error) { err = e })

	if err == nil || !strings.Contains(err.Error(), "unknown operation") {
		t.Fatalf("err = %v, want an unknown operation", err)
	}
}
