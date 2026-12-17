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

// Password is every seeded account's password.
const Password = "senha-forte-dev"

// world is the design's Atlas Logística (export/): its people, channels,
// messages, groups and employees, so the app can be compared with the prints.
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
		{"root", "Equipe Pauta", "superadmin@pauta.app"},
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

	ws, err := w.open("Atlas Logística")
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

	// The other workspaces of the switcher.
	for _, name := range []string{"Coletivo Lume", "Frota Vale"} {
		if _, err := w.open(name); err != nil {
			return err
		}
	}

	return nil
}

// open makes a workspace owned by Gabriel, as those from before superadmins are.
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
		"gabriel": "Tech lead", "carla": "Engenheira de software", "tiago": "Engenheiro de software", "rafael": "Engenheiro mobile",
		"juliana": "Gerente de produto", "pedro": "Designer", "marcos": "Coordenador de operações", "luana": "Atendimento",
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

	return people.UpdateProfile(w.ctx, w.actors["gabriel"], "Gabriel Beltrame", "Tech lead", "Foco até 15h")
}

func (w *world) channels() error {
	for _, name := range []string{"produto", "operacoes-sul", "suporte-clientes", "random"} {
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
	diretoria, err := conversations.Create(w.ctx, w.actors["gabriel"], conversations.Channel{
		Name: "diretoria", Topic: "Assuntos da liderança", Private: true,
	})
	if err != nil {
		return err
	}
	w.conv["diretoria"] = diretoria

	topics := map[string][2]string{
		"produto":          {"Roadmap do app de rastreio, decisões e releases semanais", "Decisões de produto, releases e revisão de PRs do app de rastreio."},
		"geral":            {"Avisos para toda a Atlas", "Avisos gerais da empresa."},
		"operacoes-sul":    {"Rotas, coletas e ocorrências da região Sul", "Operação das bases de Curitiba e Joinville."},
		"suporte-clientes": {"Chamados de clientes que precisam do time", "Casos que o atendimento escala para o time."},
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
	for _, name := range []string{"geral", "produto", "operacoes-sul", "suporte-clientes", "random"} {
		if err := conversations.Enroll(w.ctx, w.conv[name], everyone); err != nil {
			return err
		}
	}

	return conversations.Enroll(w.ctx, diretoria, []int64{w.people["juliana"].ID, w.people["marcos"].ID})
}

// say posts body as who in conv, at the given day (0 today, -1 yesterday)
// and time in São Paulo.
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
		{"juliana", "produto", -1, "09:10", "Checklist de release 3.8: testes no Moto G8 e iPhone 11, revisão de acessibilidade, notas da loja."},
		{"juliana", "produto", -1, "09:12", "Calendário de congelamento de código: quarta 18h, release quinta 10h."},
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

	build, err := w.say("rafael", "produto", -1, "16:42", "Subi o build 3.8.0-rc2 pra homologação. O mapa agora carrega as rotas em lote, caiu de 4,1 s pra 1,3 s no Moto G8.", nil)
	if err != nil {
		return err
	}
	for _, r := range []line{
		{"carla", "", -1, "16:50", "Testei no iPhone 11 também: 1,1 s. A lista de entregas ainda trava quando passa de 300 itens."},
		{"tiago", "", -1, "17:05", "Isso é a virtualização desligada no modo offline. Abro um card."},
		{"juliana", "", 0, "08:58", "Card PROD-1291 criado e puxado pra sprint."},
		{"gabriel", "", 0, "09:40", "Fechado: rc2 segue pra loja na quinta se o PROD-1291 entrar até quarta."},
	} {
		if _, err := w.say(r.who, "produto", r.day, r.clock, r.body, build); err != nil {
			return err
		}
	}
	for _, who := range []string{"carla", "tiago", "juliana", "pedro", "gabriel"} {
		if err := messaging.React(w.ctx, w.actors[who], build.ID, "👍"); err != nil {
			return err
		}
	}
	for _, who := range []string{"juliana", "marcos"} {
		if err := messaging.React(w.ctx, w.actors[who], build.ID, "🚀"); err != nil {
			return err
		}
	}

	if _, err := w.say("carla", "produto", 0, "09:14", "@Gabriel Beltrame revisa o cálculo de ETA antes da daily? Mudou isto:\n```\nconst eta = distanciaKm / Math.max(velocidadeMedia, 12);\nreturn addMinutes(agora, Math.ceil(eta * 60) + paradas * 4);\n```", nil); err != nil {
		return err
	}
	if _, err := w.say("tiago", "produto", 0, "09:21", "Ficou bom. Só confirmem que `paradas` conta a coleta inicial. Doc: wiki/eta-v2", nil); err != nil {
		return err
	}
	revised, err := w.say("gabriel", "produto", 0, "09:30", "Revisado. Aprovei o PR #482 com um comentário sobre o mínimo de 12 km/h em área urbana.", nil)
	if err != nil {
		return err
	}
	for _, who := range []string{"carla", "tiago", "juliana"} {
		if err := messaging.React(w.ctx, w.actors[who], revised.ID, "✅"); err != nil {
			return err
		}
	}

	for _, p := range []line{
		{"marcos", "geral", -1, "08:00", "Bom dia! A base de Joinville volta a operar no turno da noite a partir de segunda."},
		{"marcos", "operacoes-sul", 0, "07:45", "Coleta da doca 3 atrasou 20 min por causa da chuva. Rotas da manhã seguem normais."},
		{"luana", "suporte-clientes", 0, "08:31", "@Gabriel Beltrame cliente Mercado Ponto Azul diz que o rastreio mostra entrega concluída mas a nota não chegou. Pedido 88213."},
		{"pedro", "random", -1, "12:30", "Alguém sabe se o café da copa do 2º andar voltou?"},
	} {
		if _, err := w.say(p.who, p.conv, p.day, p.clock, p.body, nil); err != nil {
			return err
		}
	}

	dms := []struct {
		with  []string
		lines []line
	}{
		{[]string{"carla"}, []line{{"carla", "", 0, "09:16", "Consegue revisar o ETA?"}}},
		{[]string{"rafael"}, []line{{"gabriel", "", -1, "18:02", "Boa com o rc2!"}, {"rafael", "", -1, "18:10", "Valeu, subo o rc3 amanhã"}}},
		{[]string{"juliana", "pedro", "tiago"}, []line{{"juliana", "", -1, "15:00", "Fechamos o escopo da 3.9 na sexta?"}, {"pedro", "", -1, "15:20", "fechado então"}}},
		{[]string{"marcos"}, []line{{"marcos", "", -2, "10:00", "Te mandei a escala de dezembro."}}},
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

	// Gabriel has read everything but #suporte-clientes and Carla's DM.
	for key, conv := range w.conv {
		if key == "suporte-clientes" || key == "dm:gabriel,carla" {
			continue
		}
		if err := conversations.MarkRead(w.ctx, w.actors["gabriel"], conv.ID); err != nil && !db.IsNotFound(err) {
			return err
		}
	}

	return nil
}

// employees adds the field team and their groups. Their codes land in
// Mailpit: open one to try the first access.
func (w *world) employees() error {
	owner := w.people["marcos"].ID
	drivers, err := groups.Create(w.ctx, w.actors["gabriel"], groups.NewGroup{
		Name: "Motoristas Curitiba", Handle: "motoristas-cwb", Unit: "Curitiba", OwnerID: &owner,
		Description: "Rotas do dia, ocorrências na estrada e trocas de escala.",
		Profile:     models.RoleMessagesOnly, ChannelIDs: []int64{w.conv["operacoes-sul"].ID}, OwnChannel: true,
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
	// Left out of every group, for the "Pessoas sem grupo" list.
	if _, _, err := people.AddEmployees(w.ctx, w.actors["gabriel"], 0, []people.NewEmployee{
		{Name: "Patrícia Gomes", EmployeeNumber: "20955", Email: "patricia.gomes@example.com"},
		{Name: "Thiago Santos", EmployeeNumber: "21003", Email: "thiago.santos@example.com"},
	}); err != nil {
		return err
	}

	for _, g := range []groups.NewGroup{
		{Name: "Atendimento N1", Handle: "atendimento", Profile: models.RoleMessagesOnly,
			UserIDs: []int64{w.people["luana"].ID}, ChannelIDs: []int64{w.conv["suporte-clientes"].ID}},
		{Name: "Produto e Engenharia", Handle: "produto-eng", Profile: models.RoleMember,
			UserIDs:    []int64{w.people["carla"].ID, w.people["tiago"].ID, w.people["rafael"].ID, w.people["juliana"].ID, w.people["pedro"].ID},
			ChannelIDs: []int64{w.conv["produto"].ID}},
		{Name: "Liderança", Handle: "lideranca", Profile: models.RoleAdmin,
			UserIDs: []int64{w.people["juliana"].ID, w.people["marcos"].ID}, ChannelIDs: []int64{w.conv["diretoria"].ID, w.conv["geral"].ID}},
	} {
		if _, err := groups.Create(w.ctx, w.actors["gabriel"], g); err != nil {
			return err
		}
	}

	return nil
}
