package files_test

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/files"
	"app/tests"
)

var pdf = []byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n")

type room struct {
	client *laraveltest.Client
	ws     *models.Workspace
	owner  models.User
	carla  models.User
	conv   models.Conversation
}

func newRoom(t *testing.T) room {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	conv := tests.Channel(t, client, ws, "produto", false, &owner, &carla)

	return room{client, ws, owner, carla, conv}
}

func (r room) start(t *testing.T, user *models.User, name string, size int, mime string) models.Attachment {
	t.Helper()
	r.client.ActingAs(user).PostJSON("/w/atlas/uploads", map[string]any{
		"conversation_id": r.conv.ID, "name": name, "size": size, "mime": mime,
	}).AssertOK().AssertJSONPath("method", http.MethodPut)
	a, err := model.Query[models.Attachment]().Latest("id").First(r.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return a
}

func (r room) upload(t *testing.T, a models.Attachment, content []byte) {
	t.Helper()
	if err := storage.Put(r.client.Context(), a.DiskPath, content); err != nil {
		t.Fatal(err)
	}
}

func (r room) send(user *models.User, ids ...int64) *webtest.Response {
	path := fmt.Sprintf("/w/atlas/c/%d", r.conv.ID)
	return r.client.ActingAs(user).From(path).PostJSON(path+"/messages", map[string]any{"body": "", "attachment_ids": ids})
}

func TestAnUploadedFileGoesOutWithTheMessage(t *testing.T) {
	r := newRoom(t)
	a := r.start(t, &r.carla, "relatório final.pdf", len(pdf), "application/pdf")
	r.upload(t, a, pdf)

	r.send(&r.carla, a.ID).AssertOK()

	r.client.AssertDatabaseHas("attachments", db.Values{"id": a.ID, "status": "ready"})
	r.client.ActingAs(&r.owner).Get(fmt.Sprintf("/w/atlas/c/%d", r.conv.ID)).
		AssertProp("messages.0.attachments.0.name", "relatório final.pdf").
		AssertProp("messages.0.attachments.0.kind", "pdf").
		AssertProp("messages.0.attachments.0.size", float64(len(pdf)))
	r.client.ActingAs(&r.owner).Get("/w/atlas/files").AssertProp("files.0.name", "relatório final.pdf")
}

func TestTheKeyStaysUnderTheAttachmentsPrefix(t *testing.T) {
	r := newRoom(t)

	a := r.start(t, &r.carla, "../../etc/passwd\x00.pdf", len(pdf), "application/pdf")

	prefix := fmt.Sprintf("workspaces/%d/attachments/%d/", r.ws.ID, a.ID)
	if !strings.HasPrefix(a.DiskPath, prefix) || strings.Contains(strings.TrimPrefix(a.DiskPath, prefix), "/") ||
		strings.Contains(a.DiskPath, "..") {
		t.Errorf("disk path = %q, want one segment under %s", a.DiskPath, prefix)
	}
}

func TestUploadsAnnouncedTooLargeOrOfAForbiddenTypeAreRefused(t *testing.T) {
	r := newRoom(t)
	as := r.client.ActingAs(&r.carla)
	ask := func(size int, mime string) *webtest.Response {
		return as.PostJSON("/w/atlas/uploads", map[string]any{"conversation_id": r.conv.ID, "name": "x", "size": size, "mime": mime})
	}

	ask(25<<20+1, "application/pdf").AssertUnprocessable()
	ask(10, "text/html").AssertUnprocessable()
	ask(10, "image/svg+xml").AssertUnprocessable()
	r.client.AssertDatabaseCount("attachments", 0)
}

// Without the type in the signature, the browser could store HTML where the app announced a text.
func TestTheUploadIsSignedForTheAnnouncedType(t *testing.T) {
	r := newRoom(t)

	r.client.ActingAs(&r.carla).PostJSON("/w/atlas/uploads", map[string]any{
		"conversation_id": r.conv.ID, "name": "nota.txt", "size": 10, "mime": "text/plain; charset=utf-7",
	}).AssertOK().AssertJSONPath("headers.Content-Type.0", "text/plain")
}

func TestUploadsStopAtTheLimitsOfThePlatform(t *testing.T) {
	r := newRoom(t)
	ask := func(size int) *webtest.Response {
		return r.client.ActingAs(&r.carla).PostJSON("/w/atlas/uploads", map[string]any{"conversation_id": r.conv.ID, "name": "x", "size": size, "mime": "application/pdf"})
	}
	if _, err := db.Table("settings").Update(r.client.Context(), db.Values{"max_file_mb": 100, "storage_gb": 1}); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		ask(100 << 20).AssertOK()
	}
	ask(100<<20+1).AssertInvalidMessage("size", "O arquivo passa do limite de 100 MB.")
	ask(24 << 20).AssertOK()
	ask(1).AssertInvalidMessage("size", "O workspace não tem mais espaço para este arquivo. Fale com quem administra.")
}

func TestWhatArrivedIsCheckedBeforeItBecomesAnAttachment(t *testing.T) {
	cases := map[string][]byte{
		"bigger than announced": append(append([]byte{}, pdf...), make([]byte, 100)...),
		"html dressed as pdf":   []byte("<!DOCTYPE html><html><script>alert(1)</script></html>" + strings.Repeat(" ", len(pdf)-54)),
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRoom(t)
			a := r.start(t, &r.carla, "nota.pdf", len(pdf), "application/pdf")
			r.upload(t, a, content)

			r.send(&r.carla, a.ID).AssertUnprocessable()

			r.client.Disk("local").AssertMissing(a.DiskPath)
			r.client.AssertDatabaseMissing("attachments", db.Values{"id": a.ID})
			r.client.AssertDatabaseCount("messages", 0)
		})
	}
}

func TestAnObjectOverTheLimitIsRefusedEvenWhenAnnouncedSmall(t *testing.T) {
	r := newRoom(t)
	a := r.start(t, &r.carla, "nota.pdf", len(pdf), "application/pdf")
	r.upload(t, a, append(append([]byte{}, pdf...), make([]byte, 25<<20)...))

	r.send(&r.carla, a.ID).AssertUnprocessable()

	r.client.Disk("local").AssertMissing(a.DiskPath)
}

func TestAnUploadCantBeSwappedAfterItIsSent(t *testing.T) {
	r := newRoom(t)
	queued := queuetest.New(r.client, queuetest.Only(files.DeleteUpload{}))
	a := r.start(t, &r.carla, "nota.pdf", len(pdf), "application/pdf")
	r.upload(t, a, pdf)
	r.send(&r.carla, a.ID).AssertOK()

	r.upload(t, a, []byte("<script>alert(1)</script>"))

	sent, err := model.Find[models.Attachment](r.client.Context(), a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := storage.Get(r.client.Context(), sent.DiskPath); err != nil || !bytes.Equal(got, pdf) {
		t.Errorf("the sent file is %q (%v)", got, err)
	}
	queued.AssertPushed(func(j queuetest.Job[files.DeleteUpload]) bool { return j.Job.Path == a.DiskPath })
	if err := (files.DeleteUpload{Path: a.DiskPath}).Handle(r.client.Context()); err != nil {
		t.Fatal(err)
	}
	r.client.Disk("local").AssertMissing(a.DiskPath)
}

func TestARefusedFileLeavesNoCopyOfTheOthers(t *testing.T) {
	r := newRoom(t)
	good := r.start(t, &r.carla, "nota.pdf", len(pdf), "application/pdf")
	r.upload(t, good, pdf)
	missing := r.start(t, &r.carla, "outra.pdf", len(pdf), "application/pdf")

	r.send(&r.carla, good.ID, missing.ID).AssertUnprocessable()

	for path, err := range storage.AllFiles(r.client.Context(), "workspaces") {
		if err != nil || path != good.DiskPath {
			t.Errorf("found %s (%v)", path, err)
		}
	}
	r.send(&r.carla, good.ID).AssertOK()
}

func TestSomeoneElsesUploadCantBeAttached(t *testing.T) {
	r := newRoom(t)
	a := r.start(t, &r.owner, "nota.pdf", len(pdf), "application/pdf")
	r.upload(t, a, pdf)

	r.send(&r.carla, a.ID).AssertNotFound()

	r.client.AssertDatabaseHas("attachments", db.Values{"id": a.ID, "status": "pending", "message_id": nil})
}

func TestUploadingTakesThePermissionAndTheConversation(t *testing.T) {
	r := newRoom(t)
	if _, err := model.Query[models.RolePermission]().WhereEq("workspace_id", r.ws.ID).WhereEq("role", models.RoleMember).
		WhereEq("permission", models.PermAttachments).Update(r.client.Context(), db.Values{"allowed": false}); err != nil {
		t.Fatal(err)
	}
	outsider, _ := tests.Member(t, r.client, r.ws, models.RoleAdmin)
	body := map[string]any{"conversation_id": r.conv.ID, "name": "nota.pdf", "size": 10, "mime": "application/pdf"}

	r.client.ActingAs(&r.carla).PostJSON("/w/atlas/uploads", body).AssertForbidden()
	r.client.ActingAs(&outsider).PostJSON("/w/atlas/uploads", body).AssertNotFound()
}

func TestDownloadsTakeAccessToTheConversation(t *testing.T) {
	r := newRoom(t)
	a := r.start(t, &r.carla, "nota.pdf", len(pdf), "application/pdf")
	r.upload(t, a, pdf)
	r.send(&r.carla, a.ID).AssertOK()
	outsider, _ := tests.Member(t, r.client, r.ws, models.RoleMember)
	bruno := r.client.Create(factories.User)
	tests.Workspace(t, r.client, &bruno, "Feira")
	path := fmt.Sprintf("/w/atlas/files/%d", a.ID)

	r.client.ActingAs(&r.owner).WithoutRedirects().Get(path).AssertStatus(http.StatusFound).AssertHeader("Cache-Control", "no-store")
	r.client.ActingAs(&outsider).Get(path).AssertNotFound()
	r.client.ActingAs(&bruno).Get(fmt.Sprintf("/w/feira/files/%d", a.ID)).AssertNotFound()
	r.client.ActingAs(&outsider).Get("/w/atlas/files").AssertProp("files", []any{})
}

func TestDeletingAMessageDeletesItsFiles(t *testing.T) {
	r := newRoom(t)
	a := r.start(t, &r.carla, "nota.pdf", len(pdf), "application/pdf")
	r.upload(t, a, pdf)
	r.send(&r.carla, a.ID).AssertOK()
	msg, err := model.Query[models.Message]().Latest("id").First(r.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	sent, err := model.Find[models.Attachment](r.client.Context(), a.ID)
	if err != nil {
		t.Fatal(err)
	}

	r.client.ActingAs(&r.carla).From("/w/atlas").Delete(fmt.Sprintf("/w/atlas/messages/%d", msg.ID)).AssertOK()

	r.client.Disk("local").AssertMissing(sent.DiskPath)
	r.client.AssertDatabaseMissing("attachments", db.Values{"id": a.ID})
}

func TestUploadsNoMessageTookAreGoneAfterADay(t *testing.T) {
	r := newRoom(t)
	stale := r.start(t, &r.carla, "velho.pdf", len(pdf), "application/pdf")
	r.upload(t, stale, pdf)
	r.client.Travel(23 * time.Hour)
	fresh := r.start(t, &r.carla, "novo.pdf", len(pdf), "application/pdf")
	r.client.Travel(2 * time.Hour)

	if err := (files.PurgeStaleUploads{}).Handle(r.client.Context()); err != nil {
		t.Fatal(err)
	}

	r.client.Disk("local").AssertMissing(stale.DiskPath)
	r.client.AssertDatabaseMissing("attachments", db.Values{"id": stale.ID})
	r.client.AssertDatabaseHas("attachments", db.Values{"id": fresh.ID})
}
