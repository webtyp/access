package ui

import (
	"webtyp.com/router"
	"webtyp.com/view"
)

// Screens declares the screens access offers to the app's menu.
//
//	screens := ui.Screens(caller)
func Screens(caller router.Caller) []view.Screen {
	return ScreensWithSecondFactor(caller, nil)
}

// ScreensWithSecondFactor declares the screens access offers to the app's menu with second-factor step-up support.
func ScreensWithSecondFactor(caller router.Caller, sf view.SecondFactor) []view.Screen {
	return []view.Screen{{
		ID: ID, Label: LabelGroup, Icon: string(IconPeople), Help: helpGroup,
		Children: []view.Screen{
			{ID: RolesID, Label: LabelRoles, Icon: string(IconRoles), Permission: "access_role",
				Presenter: rolesView(caller, view.WithDescription(descRoles))},
			{ID: AssignmentsID, Label: LabelAssignments, Icon: string(IconAssignments), Permission: "access_assignment",
				PrimaryCard: NewAssignmentsViewWithSecondFactor(caller, sf), Help: descAssignments},
			{ID: AuditID, Label: LabelAudit, Icon: string(IconAudit), Permission: "access_audit",
				Presenter: auditView(caller, view.WithDescription(descAudit))},
		},
	}}
}
