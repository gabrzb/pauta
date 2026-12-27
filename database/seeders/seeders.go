package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services/access"
	"app/services/conversations"
	"app/services/groups"
	"app/services/messaging"
	"app/services/people"
	"app/services/workspaces"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

const Password = "senha-forte-dev"

type world struct {
	ctx    context.Context
	ws     *models.Workspace
	people map[string]*models.User
	actors map[string]*models.Actor
	conv   map[string]*models.Conversation
}

func database(ctx context.Context) error {
	w := &world{ctx: ctx, people: map[string]*models.User{}, actors: map[string]*models.Actor{}, conv: map[string]*models.Conversation{}}
	for _, p := range []struct{ key, name, email string }{
		{"root", "Pauta Team", "superadmin@pauta.app"},
		{"gabriel", "Gabriel Beltrame", "gabriel@atlaslog.com.br"},
		{"carla", "Carla Mendes", "carla@atlaslog.com.br"},
		{"tiago", "Tiago Lima", "tiago@atlaslog.com.br"},
		{"rafael", "Rafael Souza", "rafael@atlaslog.com.br"},
		{"juliana", "Juliana Prado", "juliana@atlaslog.com.br"},
		{"pedro", "Pedro Alves", "pedro@atlaslog.com.br"},
		{"marcos", "Marcos Oliveira", "marcos@atlaslog.com.br"},
		{"luana", "Luana Ferreira", "luana@atlaslog.com.br"},
	} {
		if err := w.user(p.key, p.name, p.email); err != nil {
			return err
		}
	}

	if err := model.Update(ctx, w.people["root"], db.Values{"superadmin": true}); err != nil {
		return err
	}
	delete(w.people, "root")

	ws, err := w.open("Atlas Logistics")
	if err != nil {
		return err
	}
	w.ws = ws
	if err := w.members(); err != nil {
		return err
	}
	if err := w.channels(); err != nil {
		return err
	}
	if err := w.messages(); err != nil {
		return err
	}
	if err := w.employees(); err != nil {
		return err
	}

	for _, name := range []string{"Lume Collective", "Vale Fleet"} {
		if _, err := w.open(name); err != nil {
			return err
		}
	}

	return nil
}

func (w *world) open(name string) (*models.Workspace, error) {
	gabriel := w.people["gabriel"]
	ws, err := workspaces.Open(w.ctx, gabriel, name, workspaces.MemberDomain(gabriel.Email))
	if err != nil {
		return nil, err
	}
	if err := model.Create(w.ctx, &models.WorkspaceMember{WorkspaceID: ws.ID, UserID: gabriel.ID, Role: models.RoleOwner}); err != nil {
		return nil, err
	}
	general, err := workspaces.GeneralChannelID(w.ctx, ws.ID)
	if err != nil {
		return nil, err
	}
	// Pauta names this channel in the platform's language; the sample data is in English.
	if _, err := model.Query[models.Conversation]().WhereEq("id", general).Update(w.ctx, db.Values{"name": "general"}); err != nil {
		return nil, err
	}
	if err := model.Create(w.ctx, &models.ConversationMember{ConversationID: general, UserID: gabriel.ID, JoinedAt: date.Now(w.ctx)}); err != nil {
		return nil, err
	}

	return ws, workspaces.CreateLink(w.ctx, ws, gabriel.ID)
}

func (w *world) user(key, name, email string) error {
	hashed, err := hash.Make(w.ctx, Password)
	if err != nil {
		return err
	}
	u := models.User{Name: name, Email: email, Password: &hashed, EmailVerifiedAt: new(date.Now(w.ctx))}
	if err := model.Create(w.ctx, &u); err != nil {
		return err
	}
	w.people[key] = &u

	return nil
}

func (w *world) members() error {
	titles := map[string]string{
		"gabriel": "Tech lead", "carla": "Software engineer", "tiago": "Software engineer", "rafael": "Mobile engineer",
		"juliana": "Product manager", "pedro": "Designer", "marcos": "Operations coordinator", "luana": "Customer support",
	}
	for key, u := range w.people {
		if key != "gabriel" {
			m := models.WorkspaceMember{WorkspaceID: w.ws.ID, UserID: u.ID, Role: models.RoleMember, AccessState: models.AccessActive}
			if err := model.Create(w.ctx, &m); err != nil {
				return err
			}
		}
		if _, err := models.ActiveMembers().WhereEq("workspace_id", w.ws.ID).WhereEq("user_id", u.ID).
			Update(w.ctx, db.Values{"title": titles[key]}); err != nil {
			return err
		}
		_, member, err := workspaces.Membership(w.ctx, w.ws.Slug, u.ID)
		if err != nil {
			return err
		}
		if w.actors[key], err = access.LoadActor(w.ctx, member); err != nil {
			return err
		}
	}

	return people.UpdateProfile(w.ctx, w.actors["gabriel"], "Gabriel Beltrame", "Tech lead", "Focusing until 3 pm")
}

func (w *world) channels() error {
	for _, name := range []string{"product", "south-operations", "customer-support", "random"} {
		if _, err := conversations.Create(w.ctx, w.actors["gabriel"], conversations.Channel{Name: name}); err != nil {
			return err
		}
	}
	all, err := model.Query[models.Conversation]().WhereEq("workspace_id", w.ws.ID).Get(w.ctx)
	if err != nil {
		return err
	}
	for i := range all {
		w.conv[*all[i].Name] = &all[i]
	}
	board, err := conversations.Create(w.ctx, w.actors["gabriel"], conversations.Channel{
		Name: "leadership-team", Topic: "Leadership matters", Private: true,
	})
	if err != nil {
		return err
	}
	w.conv["leadership-team"] = board

	topics := map[string][2]string{
		"product":          {"Tracking app roadmap, decisions and weekly releases", "Product decisions, releases and PR reviews for the tracking app."},
		"general":          {"News for everyone at Atlas", "Company-wide announcements."},
		"south-operations": {"Routes, pickups and incidents in the South", "Operations of the Curitiba and Joinville depots."},
		"customer-support": {"Customer tickets that need the team", "Cases that support escalates to the team."},
	}
	for name, t := range topics {
		if err := model.Update(w.ctx, w.conv[name], db.Values{"topic": t[0], "description": t[1]}); err != nil {
			return err
		}
	}

	everyone := []int64{}
	for _, u := range w.people {
		everyone = append(everyone, u.ID)
	}
	for _, name := range []string{"general", "product", "south-operations", "customer-support", "random"} {
		if err := conversations.Enroll(w.ctx, w.conv[name], everyone...); err != nil {
			return err
		}
	}

	return conversations.Enroll(w.ctx, board, w.people["juliana"].ID, w.people["marcos"].ID)
}

func (w *world) say(who, conv string, day int, clock, body string, parent *models.Message) (*models.Message, error) {
	var parentID *int64
	if parent != nil {
		parentID = &parent.ID
	}
	msg, err := messaging.Send(w.ctx, w.actors[who], w.conv[conv].ID, messaging.Post{Body: body, ParentID: parentID})
	if err != nil {
		return nil, err
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	at, _ := time.ParseInLocation("15:04", clock, loc)
	now := date.Now(w.ctx).In(loc)
	when := time.Date(now.Year(), now.Month(), now.Day()+day, at.Hour(), at.Minute(), 0, 0, loc)

	return msg, model.Update(w.ctx, msg, db.Values{"created_at": when, "updated_at": when})
}

func (w *world) dm(who string, with ...string) (string, error) {
	ids := []int64{}
	for _, k := range with {
		ids = append(ids, w.people[k].ID)
	}
	id, err := conversations.OpenDM(w.ctx, w.actors[who], ids)
	if err != nil {
		return "", err
	}
	conv, err := model.Find[models.Conversation](w.ctx, id)
	key := "dm:" + who
	for _, k := range with {
		key += "," + k
	}
	w.conv[key] = &conv

	return key, err
}

func (w *world) messages() error {
	type line struct {
		who, conv string
		day       int
		clock     string
		body      string
	}
	posts := []line{
		{"juliana", "product", -1, "09:10", "Release 3.8 checklist: tests on the Moto G8 and iPhone 11, accessibility review, store notes."},
		{"juliana", "product", -1, "09:12", "Code freeze schedule: Wednesday 6 pm, release Thursday 10 am."},
	}
	for _, p := range posts {
		msg, err := w.say(p.who, p.conv, p.day, p.clock, p.body, nil)
		if err != nil {
			return err
		}
		if err := messaging.Pin(w.ctx, w.actors["juliana"], msg.ID, true); err != nil {
			return err
		}
	}

	build, err := w.say("rafael", "product", -1, "16:42", "Build 3.8.0-rc2 is on staging. The map now loads routes in batches: down from 4.1 s to 1.3 s on the Moto G8.", nil)
	if err != nil {
		return err
	}
	for _, r := range []line{
		{"carla", "", -1, "16:50", "Tested on the iPhone 11 too: 1.1 s. The delivery list still freezes past 300 items."},
		{"tiago", "", -1, "17:05", "That's virtualization being off in offline mode. I'll open a card."},
		{"juliana", "", 0, "08:58", "Card PROD-1291 created and pulled into the sprint."},
		{"gabriel", "", 0, "09:40", "Deal: rc2 goes to the store on Thursday if PROD-1291 lands by Wednesday."},
	} {
		if _, err := w.say(r.who, "product", r.day, r.clock, r.body, build); err != nil {
			return err
		}
	}
	for _, who := range []string{"carla", "tiago", "juliana", "pedro", "gabriel"} {
		if err := messaging.React(w.ctx, w.actors[who], build.ID, "👍", true); err != nil {
			return err
		}
	}
	for _, who := range []string{"juliana", "marcos"} {
		if err := messaging.React(w.ctx, w.actors[who], build.ID, "🚀", true); err != nil {
			return err
		}
	}

	if _, err := w.say("carla", "product", 0, "09:14", "@Gabriel Beltrame can you review the ETA calculation before the daily? This changed:\n```\nconst eta = distanceKm / Math.max(averageSpeed, 12);\nreturn addMinutes(now, Math.ceil(eta * 60) + stops * 4);\n```", nil); err != nil {
		return err
	}
	if _, err := w.say("tiago", "product", 0, "09:21", "Looks good. Just confirm that `stops` counts the first pickup. Doc: wiki/eta-v2", nil); err != nil {
		return err
	}
	revised, err := w.say("gabriel", "product", 0, "09:30", "Reviewed. I approved PR #482 with a comment about the 12 km/h minimum in urban areas.", nil)
	if err != nil {
		return err
	}
	for _, who := range []string{"carla", "tiago", "juliana"} {
		if err := messaging.React(w.ctx, w.actors[who], revised.ID, "✅", true); err != nil {
			return err
		}
	}

	for _, p := range []line{
		{"marcos", "general", -1, "08:00", "Good morning! The Joinville depot is back on the night shift from Monday."},
		{"marcos", "south-operations", 0, "07:45", "The dock 3 pickup is 20 min late because of the rain. Morning routes are on schedule."},
		{"luana", "customer-support", 0, "08:31", "@Gabriel Beltrame our customer Mercado Ponto Azul says tracking shows the delivery as done, but the invoice never arrived. Order 88213."},
		{"pedro", "random", -1, "12:30", "Does anyone know if the 2nd floor coffee machine is back?"},
	} {
		if _, err := w.say(p.who, p.conv, p.day, p.clock, p.body, nil); err != nil {
			return err
		}
	}

	dms := []struct {
		with  []string
		lines []line
	}{
		{[]string{"carla"}, []line{{"carla", "", 0, "09:16", "Can you review the ETA?"}}},
		{[]string{"rafael"}, []line{{"gabriel", "", -1, "18:02", "Nice work on rc2!"}, {"rafael", "", -1, "18:10", "Thanks, I'll ship rc3 tomorrow"}}},
		{[]string{"juliana", "pedro", "tiago"}, []line{{"juliana", "", -1, "15:00", "Shall we settle the 3.9 scope on Friday?"}, {"pedro", "", -1, "15:20", "deal"}}},
		{[]string{"marcos"}, []line{{"marcos", "", -2, "10:00", "I sent you the December shifts."}}},
	}
	for _, d := range dms {
		key, err := w.dm("gabriel", d.with...)
		if err != nil {
			return err
		}
		for _, l := range d.lines {
			if _, err := w.say(l.who, key, l.day, l.clock, l.body, nil); err != nil {
				return err
			}
		}
	}

	for key, conv := range w.conv {
		if key == "customer-support" || key == "dm:gabriel,carla" {
			continue
		}
		if err := conversations.MarkRead(w.ctx, w.actors["gabriel"], conv.ID); err != nil && !db.IsNotFound(err) {
			return err
		}
	}

	return nil
}

func (w *world) employees() error {
	owner := w.people["marcos"].ID
	drivers, err := groups.Create(w.ctx, w.actors["gabriel"], groups.NewGroup{
		Name: "Curitiba Drivers", Handle: "drivers-cwb", Unit: "Curitiba", OwnerID: &owner,
		Description: "Daily routes, incidents on the road and shift swaps.",
		Profile:     models.RoleMessagesOnly, ChannelIDs: []int64{w.conv["south-operations"].ID}, OwnChannel: true,
	})
	if err != nil {
		return err
	}
	if _, _, err := people.AddEmployees(w.ctx, w.actors["gabriel"], drivers.ID, []people.NewEmployee{
		{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto.nunes@example.com"},
		{Name: "Aline Costa", EmployeeNumber: "20311", Email: "aline.costa@example.com"},
		{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego.martins@example.com"},
		{Name: "Lucas Araújo", EmployeeNumber: "20902", Email: "lucas.araujo@example.com"},
	}); err != nil {
		return err
	}
	if _, _, err := people.AddEmployees(w.ctx, w.actors["gabriel"], 0, []people.NewEmployee{
		{Name: "Patrícia Gomes", EmployeeNumber: "20955", Email: "patricia.gomes@example.com"},
		{Name: "Thiago Santos", EmployeeNumber: "21003", Email: "thiago.santos@example.com"},
	}); err != nil {
		return err
	}

	for _, g := range []groups.NewGroup{
		{Name: "Support L1", Handle: "support", Profile: models.RoleMessagesOnly,
			UserIDs: []int64{w.people["luana"].ID}, ChannelIDs: []int64{w.conv["customer-support"].ID}},
		{Name: "Product and Engineering", Handle: "product-eng", Profile: models.RoleMember,
			UserIDs:    []int64{w.people["carla"].ID, w.people["tiago"].ID, w.people["rafael"].ID, w.people["juliana"].ID, w.people["pedro"].ID},
			ChannelIDs: []int64{w.conv["product"].ID}},
		{Name: "Leadership", Handle: "leadership", Profile: models.RoleAdmin,
			UserIDs: []int64{w.people["juliana"].ID, w.people["marcos"].ID}, ChannelIDs: []int64{w.conv["leadership-team"].ID, w.conv["general"].ID}},
	} {
		if _, err := groups.Create(w.ctx, w.actors["gabriel"], g); err != nil {
			return err
		}
	}

	return nil
}
