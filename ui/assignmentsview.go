package ui

import (
	"webtyp.com/access"
	passkey "webtyp.com/auth/passkey/wire"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	"webtyp.com/fetch"
	. "webtyp.com/html"
	"webtyp.com/json"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/rpc"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NameAssignmentsView is the widget identity of the multi-role assignments screen.
const NameAssignmentsView = widget.Name("accessassignments")

const (
	PartAssignHeader = widget.Part("header")
	PartAssignList   = widget.Part("list")
	PartAssignCard   = widget.Part("card")
	PartAssignPerson = widget.Part("person")
	PartAssignEmail  = widget.Part("email")
	PartAssignChips  = widget.Part("chips")
	PartAssignChip   = widget.Part("chip")
	PartAssignToggle = widget.Part("toggle")
	PartAssignInvite = widget.Part("invite")
	PartAssignInput  = widget.Part("input")
	PartAssignBtn    = widget.Part("btn")
	PartAssignError  = widget.Part("error")
)

var (
	clsAssignRoot   = NameAssignmentsView.Root()
	clsAssignHeader = NameAssignmentsView.Class(PartAssignHeader)
	clsAssignList   = NameAssignmentsView.Class(PartAssignList)
	clsAssignCard   = NameAssignmentsView.Class(PartAssignCard)
	clsAssignPerson = NameAssignmentsView.Class(PartAssignPerson)
	clsAssignEmail  = NameAssignmentsView.Class(PartAssignEmail)
	clsAssignChips  = NameAssignmentsView.Class(PartAssignChips)
	clsAssignChip   = NameAssignmentsView.Class(PartAssignChip)
	clsAssignToggle = NameAssignmentsView.Class(PartAssignToggle)
	clsAssignInvite = NameAssignmentsView.Class(PartAssignInvite)
	clsAssignInput  = NameAssignmentsView.Class(PartAssignInput)
	clsAssignBtn    = NameAssignmentsView.Class(PartAssignBtn)
	clsAssignError  = NameAssignmentsView.Class(PartAssignError)
)

const (
	textAssignSearch  lang.Text = "Filter by person..."
	textInviteEmail   lang.Text = "Invite by e-mail"
	textInviteAction  lang.Text = "Assign"
	textNoRoles       lang.Text = "No roles assigned"
	textPickRole      lang.Text = "Select role"
	textMFARequired   lang.Text = "This section requires a second factor"
	textVerifyPasskey lang.Text = "Verify with passkey"
	textEnrollPasskey lang.Text = "Register passkey"
	textInvitePasskey lang.Text = "Invite passkey"
	textRevokePasskey lang.Text = "Revoke passkeys"
)

// AssignmentsView lists one row per person with coloured chips for all their roles
// and lets an administrator toggle multiple roles per person directly.
type AssignmentsView struct {
	Element
	caller       router.Caller
	secondFactor view.SecondFactor

	people      []*access.Person
	roles       []*access.RoleRecord
	assignments []*access.Assignment

	search      *SignalString
	expandedID  *SignalString
	inviteEmail *SignalString
	inviteRole  *SignalString
	errMsg      *SignalString
	mfaRequired *SignalBool
	passkeyCode *SignalString
	issuedCode  *SignalString
	body        *SignalNodes
	roleSelect  *SignalNodes
}

func (v *AssignmentsView) WidgetName() widget.Name { return NameAssignmentsView }
func (v *AssignmentsView) WidgetKind() widget.Kind { return widget.Region }

// NewAssignmentsView creates the multi-role assignments screen component.
func NewAssignmentsView(caller router.Caller) Component {
	return NewAssignmentsViewWithSecondFactor(caller, nil)
}

// NewAssignmentsViewWithSecondFactor creates the multi-role assignments screen with second-factor step-up support.
func NewAssignmentsViewWithSecondFactor(caller router.Caller, sf view.SecondFactor) Component {
	return &AssignmentsView{
		caller:       caller,
		secondFactor: sf,
		search:       NewString(""),
		expandedID:   NewString(""),
		inviteEmail:  NewString(""),
		inviteRole:   NewString(""),
		errMsg:       NewString(""),
		mfaRequired:  NewBool(false),
		passkeyCode:  NewString(""),
		issuedCode:   NewString(""),
		body:         NewNodes(),
		roleSelect:   NewNodes(),
	}
}

// Activate reloads people, roles and assignments each time the screen opens (never in Init, before sign-in).
func (v *AssignmentsView) Activate() {
	v.reload()
}

func (v *AssignmentsView) reload() {
	v.errMsg.Set("")
	v.mfaRequired.Set(false)
	var people access.PersonList
	var roles access.RoleRecordList
	var assigns access.AssignmentList
	pending := 3

	done := func(err error) {
		if err != nil {
			if rpcErr, ok := err.(*rpc.Error); ok && rpcErr.Challenge == router.ChallengeMFARequired {
				v.mfaRequired.Set(true)
			} else {
				v.errMsg.Set(err.Error())
			}
		}
		pending--
		if pending == 0 {
			v.people = people
			v.roles = roles
			v.assignments = assigns
			v.renderRoleOptions()
			v.rebuildList()
		}
	}

	readAll := func(entity string, into model.Decodable) {
		op := router.Operation{Module: access.ModelName, Entity: entity, Action: model.Read}
		v.caller.Call(op, &crud.ReadArgs{Limit: 500}, into, done)
	}
	readAll((&access.Person{}).ModelName(), &people)
	readAll((&access.RoleRecord{}).ModelName(), &roles)
	readAll((&access.Assignment{}).ModelName(), &assigns)
}

func (v *AssignmentsView) renderRoleOptions() {
	opts := make([]*Element, 0, len(v.roles)+1)
	opts = append(opts, Option("", lang.Translate(textPickRole).String()))
	for _, r := range v.roles {
		opts = append(opts, Option(r.Code, r.Name))
	}
	v.roleSelect.Set(opts)
}

func (v *AssignmentsView) toneFor(roleCode string) string {
	for _, r := range v.roles {
		if r.Code == roleCode && r.Tone != "" {
			return r.Tone
		}
	}
	return ""
}

func toneCSSValue(tone string) string {
	if tone == "" {
		return ""
	}
	if tone[0] == '#' {
		return tone
	}
	return "var(--palette-" + tone + ")"
}

func (v *AssignmentsView) roleNameFor(roleCode string) string {
	for _, r := range v.roles {
		if r.Code == roleCode && r.Name != "" {
			return r.Name
		}
	}
	return roleCode
}

func (v *AssignmentsView) assignmentID(userID, roleCode string) string {
	for _, a := range v.assignments {
		if a.UserId == userID && a.RoleCode == roleCode {
			return a.Id
		}
	}
	return ""
}

func (v *AssignmentsView) userRoles(userID string) []string {
	var out []string
	for _, a := range v.assignments {
		if a.UserId == userID {
			out = append(out, a.RoleCode)
		}
	}
	return out
}

func (v *AssignmentsView) toggleRole(userID, roleCode string) {
	v.errMsg.Set("")
	if id := v.assignmentID(userID, roleCode); id != "" {
		op := router.Operation{Module: access.ModelName, Entity: (&access.Assignment{}).ModelName(), Action: model.Delete}
		v.caller.Call(op, &crud.DeleteArgs{IDs: []string{id}}, nil, func(err error) {
			if err != nil {
				v.errMsg.Set(err.Error())
				return
			}
			v.reload()
		})
		return
	}
	rec := &access.Assignment{UserId: userID, RoleCode: roleCode}
	op := router.Operation{Module: access.ModelName, Entity: rec.ModelName(), Action: model.Create}
	v.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, nil, func(err error) {
		if err != nil {
			v.errMsg.Set(err.Error())
			return
		}
		v.reload()
	})
}

func (v *AssignmentsView) inviteByEmail() {
	email := v.inviteEmail.Get()
	role := v.inviteRole.Get()
	if email == "" || role == "" {
		return
	}
	v.errMsg.Set("")
	rec := &access.Assignment{Email: email, RoleCode: role}
	op := router.Operation{Module: access.ModelName, Entity: rec.ModelName(), Action: model.Create}
	v.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, nil, func(err error) {
		if err != nil {
			v.errMsg.Set(err.Error())
			return
		}
		v.inviteEmail.Set("")
		v.reload()
	})
}

func containsFold(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	lh := toLowerASCII(haystack)
	ln := toLowerASCII(needle)
	if len(ln) > len(lh) {
		return false
	}
	for i := 0; i <= len(lh)-len(ln); i++ {
		if lh[i:i+len(ln)] == ln {
			return true
		}
	}
	return false
}

func toLowerASCII(s string) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= 'A' && b[i] <= 'Z' {
			b[i] += 'a' - 'A'
		}
	}
	return string(b)
}

func (v *AssignmentsView) rebuildList() {
	q := v.search.Get()
	exp := v.expandedID.Get()
	cards := make([]*Element, 0, len(v.people))

	for _, p := range v.people {
		if !containsFold(p.Name, q) && !containsFold(p.Email, q) {
			continue
		}
		uid := p.Id
		held := v.userRoles(uid)
		isExpanded := exp == uid

		chips := Div().Set(clsAssignChips.AsAttr())
		if len(held) == 0 {
			chips.Child(Span().Set(clsAssignEmail.AsAttr()).Text(lang.Translate(textNoRoles).String()))
		} else {
			for _, rc := range held {
				chip := Span().Set(clsAssignChip.AsAttr()).Text(v.roleNameFor(rc))
				if val := toneCSSValue(v.toneFor(rc)); val != "" {
					chip.Attr("data-toned", "1").BindStyleProp("--tone-color", NewString(val))
				}
				chips.Child(chip)
			}
		}

		header := Div().Set(clsAssignPerson.AsAttr()).
			Child(Strong().Text(p.Name)).
			Child(Span().Set(clsAssignEmail.AsAttr()).Text(p.Email)).
			OnClick(func(Event) {
				if v.expandedID.Get() == uid {
					v.expandedID.Set("")
				} else {
					v.expandedID.Set(uid)
				}
				v.rebuildList()
			})

		heldKey := ""
		for _, rc := range held {
			heldKey += "," + rc
		}
		card := Div().Set(clsAssignCard.AsAttr()).Key("person-" + uid + "-" + boolStr(isExpanded) + heldKey).
			Child(header, chips)

		if isExpanded {
			toggles := Div().Set(clsAssignChips.AsAttr())
			for _, r := range v.roles {
				code := r.Code
				active := v.assignmentID(uid, code) != ""
				btn := Button().
					Attr("type", "button").
					Set(clsAssignToggle.AsAttr()).
					Attr("aria-pressed", boolStr(active)).
					Text(r.Name)
				if active {
					if val := toneCSSValue(v.toneFor(code)); val != "" {
						btn.Attr("data-toned", "1").BindStyleProp("--tone-color", NewString(val))
					}
				}
				btn.OnClick(func(Event) { v.toggleRole(uid, code) })
				toggles.Child(btn)
			}
			invitePK := Button().Attr("type", "button").Set(clsAssignBtn.AsAttr()).
				Text(lang.Translate(textInvitePasskey).String()).
				OnClick(func(Event) { v.invitePasskey(uid) })
			revokePK := Button().Attr("type", "button").Set(clsAssignBtn.AsAttr()).
				Text(lang.Translate(textRevokePasskey).String()).
				OnClick(func(Event) { v.revokePasskeys(uid) })
			toggles.Child(invitePK, revokePK)
			card.Child(toggles)
		}

		cards = append(cards, card)
	}

	v.body.Set(cards)
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func (v *AssignmentsView) Render() *Element {
	searchInput := NewElement("input").
		Attr("type", "search").
		Attr("name", "access-assign-search").
		Attr("placeholder", lang.Translate(textAssignSearch).String()).
		Set(clsAssignInput.AsAttr()).
		Bind(v.search).
		OnInput(func(e Event) {
			v.search.Set(e.TargetValue())
			v.rebuildList()
		})

	emailInput := NewElement("input").
		Attr("type", "email").
		Attr("name", "access-invite-email").
		Attr("placeholder", lang.Translate(textInviteEmail).String()).
		Set(clsAssignInput.AsAttr()).
		Bind(v.inviteEmail).
		OnInput(func(e Event) { v.inviteEmail.Set(e.TargetValue()) })

	roleSel := NewElement("select").
		Attr("name", "access-invite-role").
		Set(clsAssignInput.AsAttr()).
		Bind(v.inviteRole).
		OnChange(func(e Event) { v.inviteRole.Set(e.TargetValue()) }).
		BindChildren(v.roleSelect)

	inviteBtn := Button().
		Attr("type", "button").
		Set(clsAssignBtn.AsAttr()).
		Text(lang.Translate(textInviteAction).String()).
		OnClick(func(Event) { v.inviteByEmail() })

	inviteBar := Div().Set(clsAssignInvite.AsAttr()).
		Child(emailInput, roleSel, inviteBtn)

	errLine := Show(DeriveBool(func() bool { return v.errMsg.Get() != "" }), func() *Element {
		return P().Set(clsAssignError.AsAttr()).BindText(v.errMsg)
	})
	mfaCard := Show(v.mfaRequired, func() *Element {
		msg := P().Text(lang.Translate(textMFARequired).String())
		if v.secondFactor == nil {
			return Div().Set(clsAssignCard.AsAttr()).Child(msg)
		}
		verifyBtn := Button().Attr("type", "button").Set(clsAssignBtn.AsAttr()).
			Text(lang.Translate(textVerifyPasskey).String()).
			OnClick(func(Event) {
				v.secondFactor.Verify(func(err error) {
					if err != nil {
						v.errMsg.Set(err.Error())
						return
					}
					v.reload()
				})
			})
		codeIn := NewElement("input").Attr("type", "text").Attr("name", "passkey-invitation-code").
			Attr("placeholder", "00000-00000").Set(clsAssignInput.AsAttr()).Bind(v.passkeyCode).
			OnInput(func(e Event) { v.passkeyCode.Set(e.TargetValue()) })
		enrollBtn := Button().Attr("type", "button").Set(clsAssignBtn.AsAttr()).
			Text(lang.Translate(textEnrollPasskey).String()).
			OnClick(func(Event) {
				v.secondFactor.Enroll(v.passkeyCode.Get(), func(err error) {
					if err != nil {
						v.errMsg.Set(err.Error())
						return
					}
					v.reload()
				})
			})
		return Div().Set(clsAssignCard.AsAttr()).Child(msg, verifyBtn, codeIn, enrollBtn)
	})
	issuedBanner := Show(DeriveBool(func() bool { return v.issuedCode.Get() != "" }), func() *Element {
		return P().Set(clsAssignCard.AsAttr()).BindText(v.issuedCode)
	})

	header := Div().Set(clsAssignHeader.AsAttr()).Child(searchInput, inviteBar)
	list := Div().Set(clsAssignList.AsAttr()).BindChildren(v.body)

	return Div().Set(clsAssignRoot.AsAttr()).Child(header, errLine, mfaCard, issuedBanner, list)
}

func (v *AssignmentsView) invitePasskey(userID string) {
	v.errMsg.Set("")
	v.issuedCode.Set("")
	fetch.Post(passkey.PathInvite).ContentTypeJSON().Body([]byte(`{"user_id":"` + userID + `"}`)).Send(func(resp *fetch.Response, err error) {
		if err != nil || resp == nil || resp.Status != 200 {
			v.errMsg.Set("could not create passkey invitation")
			return
		}
		var out passkeyCodeResp
		if json.Decode(resp.Text(), &out) == nil && out.Code != "" {
			v.issuedCode.Set(out.Code)
		}
	})
}

func (v *AssignmentsView) revokePasskeys(userID string) {
	v.errMsg.Set("")
	fetch.Post(passkey.PathRevoke).ContentTypeJSON().Body([]byte(`{"user_id":"` + userID + `"}`)).Send(func(resp *fetch.Response, err error) {
		if err != nil || resp == nil || resp.Status != 204 {
			v.errMsg.Set("could not revoke passkeys")
		}
	})
}

type passkeyCodeResp struct{ Code string }

func (r *passkeyCodeResp) IsNil() bool { return r == nil }
func (r *passkeyCodeResp) DecodeFields(rd model.FieldReader) {
	r.Code, _ = rd.String("code")
}
