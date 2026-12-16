package access_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/groups"
	"app/services/people"
	"app/tests"
)

const administersElsewhere = "Carla Mendes já administra outro workspace."

// twoWorkspaces is Atlas, where Carla is an ordinary member, and Feira, each
// with an owner of its own.
type twoWorkspaces struct {
	*testing.T
	client       *laraveltest.Client
	atlas, feira *models.Workspace
	ana, bruno   models.User // own Atlas and Feira
	carla        models.User
	inAtlas      models.WorkspaceMember
}

func newTwoWorkspaces(t *testing.T) twoWorkspaces {
	client := tests.New(t)
	w := twoWorkspaces{T: t, client: client, ana: client.Create(factories.User), bruno: client.Create(factories.User)}
	w.atlas = tests.Workspace(t, client, &w.ana, "Atlas")
	w.feira = tests.Workspace(t, client, &w.bruno, "Feira")
	w.carla = client.Create(factories.User, func(u *models.User) { u.Name = "Carla Mendes" })
	w.inAtlas = w.join(w.atlas, &w.carla, models.RoleMember)

	return w
}

func (w twoWorkspaces) must(err error) {
	w.Helper()
	if err != nil {
		w.Fatal(err)
	}
}

func (w twoWorkspaces) join(ws *models.Workspace, user *models.User, role models.Role) models.WorkspaceMember {
	w.Helper()
	m := models.WorkspaceMember{WorkspaceID: ws.ID, UserID: user.ID, Role: role}
	w.must(model.Create(w.client.Context(), &m))

	return m
}

func (w twoWorkspaces) group(ws *models.Workspace, owner *models.User, name string, profile models.Role, people ...int64) *models.Group {
	w.Helper()
	actor := &models.Actor{UserID: owner.ID, WorkspaceID: ws.ID, Role: models.RoleOwner}
	g, err := groups.Create(w.client.Context(), actor, groups.NewGroup{Name: name, Handle: name, Profile: profile, UserIDs: people})
	w.must(err)

	return g
}

func (w twoWorkspaces) promote() *webtest.Response {
	return w.client.ActingAs(&w.ana).From("/w/atlas/admin").
		PatchJSON(fmt.Sprintf("/w/atlas/admin/members/%d", w.inAtlas.ID), map[string]any{"role": "admin"})
}

func (w twoWorkspaces) assertRole(role models.Role) {
	w.Helper()
	w.client.AssertDatabaseHas("workspace_members", db.Values{"id": w.inAtlas.ID, "role": role})
}

func TestAnAdminElsewhereCannotBePromoted(t *testing.T) {
	for name, administer := range map[string]func(w twoWorkspaces){
		"owner": func(w twoWorkspaces) { w.join(w.feira, &w.carla, models.RoleOwner) },
		"admin": func(w twoWorkspaces) { w.join(w.feira, &w.carla, models.RoleAdmin) },
		"group": func(w twoWorkspaces) {
			w.join(w.feira, &w.carla, models.RoleMember)
			w.group(w.feira, &w.bruno, "chefia", models.RoleAdmin, w.carla.ID)
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newTwoWorkspaces(t)
			administer(w)

			w.promote().AssertFlash("toast", administersElsewhere)

			w.assertRole(models.RoleMember)
		})
	}
}

func TestAnAdminElsewhereCannotEnterAnAdminGroup(t *testing.T) {
	w := newTwoWorkspaces(t)
	w.join(w.feira, &w.carla, models.RoleAdmin)
	board := w.group(w.atlas, &w.ana, "diretoria", models.RoleAdmin, w.ana.ID)
	drivers := w.group(w.atlas, &w.ana, "motoristas", models.RoleMember, w.carla.ID)
	page := func(g *models.Group) string { return fmt.Sprintf("/w/atlas/admin/groups/%d", g.ID) }
	as := w.client.ActingAs(&w.ana)

	as.From("/w/atlas/admin/groups/new").PostJSON("/w/atlas/admin/groups", map[string]any{
		"name": "Chefia", "profile": "admin", "user_ids": []int64{w.carla.ID},
	}).AssertInvalidMessage("user_ids", administersElsewhere)
	w.client.AssertDatabaseMissing("groups", db.Values{"name": "Chefia"})

	as.From(page(board)).PostJSON(page(board)+"/members", map[string]any{"user_ids": []int64{w.carla.ID}}).
		AssertFlash("toast", administersElsewhere)
	as.From(page(drivers)).PostJSON(page(drivers)+"/moves", map[string]any{"user_ids": []int64{w.carla.ID}, "to": board.ID}).
		AssertFlash("toast", administersElsewhere)
	w.client.AssertDatabaseMissing("group_members", db.Values{"group_id": board.ID, "user_id": w.carla.ID})
	w.client.AssertDatabaseHas("group_members", db.Values{"group_id": drivers.ID, "user_id": w.carla.ID})
}

func TestAnAdminElsewhereCannotBeAnEmployeeInAnAdminGroup(t *testing.T) {
	w := newTwoWorkspaces(t)
	board := w.group(w.atlas, &w.ana, "diretoria", models.RoleAdmin, w.ana.ID)

	w.client.ActingAs(&w.ana).From("/w/atlas/admin/employees").PostJSON("/w/atlas/admin/employees", map[string]any{
		"group_id": board.ID,
		"lines": []people.NewEmployee{
			{Name: "Rui Costa", EmployeeNumber: "1234", Email: "rui@atlas.com.br"},
			{Name: w.bruno.Name, EmployeeNumber: "1235", Email: w.bruno.Email},
		},
	}).AssertInvalidMessage("group_id", w.bruno.Name+" já administra outro workspace.")

	w.client.AssertDatabaseMissing("workspace_members", db.Values{"workspace_id": w.atlas.ID, "role": "messages_only"})
	w.client.AssertDatabaseMissing("users", db.Values{"email": "rui@atlas.com.br"})
}

func TestAnAdminElsewhereMayBeAMemberAndEnterAnOrdinaryGroup(t *testing.T) {
	w := newTwoWorkspaces(t)
	w.join(w.feira, &w.carla, models.RoleAdmin)
	drivers := w.group(w.atlas, &w.ana, "motoristas", models.RoleMember, w.ana.ID)
	path := fmt.Sprintf("/w/atlas/admin/groups/%d", drivers.ID)

	w.client.ActingAs(&w.ana).From(path).PostJSON(path+"/members", map[string]any{"user_ids": []int64{w.carla.ID}}).AssertOK()

	w.client.AssertDatabaseHas("group_members", db.Values{"group_id": drivers.ID, "user_id": w.carla.ID})
	w.client.ActingAs(&w.carla).Get("/w/atlas/activity").AssertOK().AssertProp("role", "member")
}

func TestARemovedAdminMayAdministerAnotherWorkspace(t *testing.T) {
	w := newTwoWorkspaces(t)
	m := w.join(w.feira, &w.carla, models.RoleAdmin)
	w.client.ActingAs(&w.bruno).Delete(fmt.Sprintf("/w/feira/admin/members/%d", m.ID)).AssertOK()

	w.promote().AssertOK()

	w.assertRole(models.RoleAdmin)
}

func TestComingBackToAnAdminGroupChecksTheRule(t *testing.T) {
	w := newTwoWorkspaces(t)
	emails := mailtest.New(w.client)
	w.group(w.atlas, &w.ana, "diretoria", models.RoleAdmin, w.carla.ID)
	w.client.ActingAs(&w.ana).Delete(fmt.Sprintf("/w/atlas/admin/members/%d", w.inAtlas.ID)).AssertOK()
	w.join(w.feira, &w.carla, models.RoleAdmin)
	w.client.ActingAs(&w.ana).PostJSON("/w/atlas/admin/invites", map[string]any{"emails": []string{w.carla.Email}}).AssertOK()
	code := tests.LastInvite(t, emails)

	w.client.ActingAs(&w.carla).From("/invite/"+code).Post("/invite/"+code, nil).AssertInvalidMessage("invite", administersElsewhere)

	w.client.AssertDatabaseMissing("workspace_members", db.Values{"id": w.inAtlas.ID, "removed_at": nil})
	w.client.AssertDatabaseHas("invites", db.Values{"code": code, "accepted_at": nil})

	w.client.ActingAs(&w.ana).From("/w/atlas/admin/employees").PostJSON("/w/atlas/admin/employees", map[string]any{
		"lines": []people.NewEmployee{{Name: w.carla.Name, EmployeeNumber: "1234", Email: w.carla.Email}},
	}).AssertInvalidMessage("group_id", administersElsewhere)
	w.client.AssertDatabaseMissing("workspace_members", db.Values{"id": w.inAtlas.ID, "removed_at": nil})
}

func TestWhoeverAlreadyAdministersTwoKeepsBoth(t *testing.T) {
	w := newTwoWorkspaces(t)
	w.join(w.feira, &w.ana, models.RoleAdmin)

	w.client.ActingAs(&w.ana).Get("/w/atlas/admin").AssertOK()
	w.client.ActingAs(&w.ana).Get("/w/feira/admin").AssertOK()
}
