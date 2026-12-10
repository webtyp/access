package seed

import (
	"webtyp.com/access"
	"webtyp.com/access/migrate"
	"webtyp.com/access/ui"
	"webtyp.com/auth"
	"webtyp.com/auth/authority"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/palette"
	palettemigrate "webtyp.com/palette/migrate"
	paletteseed "webtyp.com/palette/seed"
	paletteui "webtyp.com/palette/ui"
	"webtyp.com/rbac"
	"webtyp.com/storage/mem"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

const (
	demoProjectID = "demo-project"
	demoActor     = "seed-system"
)

// Demo builds a runnable demo of access on an in-memory database: the roles and the assignment of Load, administered
// by a signed-in administrator. The webtyp daemon draws it with the chassis.
//
//	demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	db := orm.New(mem.New())
	users, err := authority.New(db, auth.Config{IDs: ids, Events: &inprocess.Broker{}})
	if err != nil {
		return view.Demo{}, err
	}
	roles, err := rbac.New(db)
	if err != nil {
		return view.Demo{}, err
	}
	mod, err := access.New(access.Deps{
		DB:        db,
		IDs:       ids,
		Users:     users,
		Roles:     roles,
		ProjectID: demoProjectID,
		Assurance: model.AssuranceSingleFactor,
	})
	if err != nil {
		return view.Demo{}, err
	}
	if err := Load(mod); err != nil {
		return view.Demo{}, err
	}
	// The clinic palette: a role's colour is chosen from it, as in the app.
	colors, err := palette.New(db, ids, demoProjectID)
	if err != nil {
		return view.Demo{}, err
	}
	if err := paletteseed.Load(colors); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:    string(ui.LabelGroup),
		Timezone: "UTC",
		Cases:    []view.DemoCase{{ActingAs: demoActor}},
		Modules:  []crud.Module{mod, colors},
		Migrations: []ddl.Step{
			{Name: "auth", Run: authority.Migrate},
			{Name: "rbac", Run: rbac.Migrate},
			{Name: access.ModelName, Run: migrate.Migrate},
			{Name: palette.ModelName, Run: palettemigrate.Migrate},
		},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return append(ui.Screens(d.Caller), paletteui.Screens(d)...)
		},
	}, nil
}
