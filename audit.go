package access

import (
	"webtyp.com/time"
)

// Actions recorded by this module. An app records its own actions with
// Record and its own constants.
const (
	AuditRoleSave   = "role.save"
	AuditRoleDelete = "role.delete"
	AuditAssign     = "role.assign"
	AuditRevoke     = "role.revoke"
)

// AuditListLimit is how many rows list_audit returns, newest first.
const AuditListLimit = 200

// Record writes one audit row. actorUserID is the user who acted ("" for the
// system); the row stores that user's e-mail so it stays readable after the
// user is gone.
//
// Example: err := m.Record(ctx.UserID(), "project.create", "proj_x", "Mi proyecto")
func (m *Module) Record(actorUserID, action, target, detail string) error {
	actor := ""
	if actorUserID != "" {
		if u, err := m.users.UserByID(actorUserID); err == nil {
			actor = u.Email
		}
	}
	now := time.NowNano()
	if now <= m.lastAuditNano {
		now = m.lastAuditNano + 1
	}
	m.lastAuditNano = now
	return m.db.Create(&AuditEntry{
		Id:         m.ids.NewID(),
		ActorEmail: actor,
		Action:     action,
		Target:     target,
		Detail:     detail,
		CreatedAt:  now,
	})
}

// ListAudit returns the newest AuditListLimit rows, newest first.
func (m *Module) ListAudit(search, after string, limit int64) ([]AuditEntry, error) {
	qb := m.db.Query(&AuditEntry{})
	if search != "" {
		qb = qb.Where(AuditEntry_.ActorEmail).Like("%" + search + "%")
	}
	if after != "" {
		qb = qb.Where(AuditEntry_.Id).Gt(after)
	}
	qb = qb.OrderBy(AuditEntry_.Id).Asc().Limit(int(limit))
	var ptrs AuditEntryList
	err := qb.ReadList(&ptrs)
	if err != nil {
		return nil, err
	}
	out := make([]AuditEntry, len(ptrs))
	for i, p := range ptrs {
		out[i] = *p
	}
	return out, nil
}
