package ui

import (
	"webtyp.com/access"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

// rolesView builds the Presenter for the roles CRUD screen.
func rolesView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: access.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &access.RoleRecordList{} },
	)
	return view.New(b, &access.RoleRecord{}, append([]view.Option{view.WithTitle(LabelRoles)}, opts...)...)
}

// auditView builds the Presenter for the audit trail (read-only list).
func auditView(caller router.Caller, opts ...view.Option) view.Presenter {
	b := view.NewCallerLister(caller,
		view.Ops{Module: access.ModelName, Page: view.Page{First: 50, Size: 50, More: true}},
		func() model.TableSlice { return &access.AuditEntryList{} },
	)
	return view.New(b, &access.AuditEntry{}, append([]view.Option{view.WithTitle(LabelAudit)}, opts...)...)
}
