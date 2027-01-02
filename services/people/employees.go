package people

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/urls"

	"app/events"
	"app/lang"
	"app/mails"
	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/groups"
	"app/services/identity"
	"app/services/platform"
)

type Employee struct {
	ID             int64              `json:"id"`
	UserID         int64              `json:"user_id"`
	Name           string             `json:"name"`
	EmployeeNumber *string            `json:"employee_number"`
	Email          string             `json:"email"`
	AccessState    models.AccessState `json:"access_state"`
	BlockedAt      *time.Time         `json:"blocked_at"`
	GroupID        *int64             `json:"group_id"`
	GroupName      *string            `json:"group_name"`
	CodeSentAt     *time.Time         `json:"code_sent_at"`
}

type NewEmployee struct {
	Name           string `json:"name"`
	EmployeeNumber string `json:"employee_number"`
	Email          string `json:"email"`
}

type LineError struct {
	Line    int    `json:"line"`
	Name    string `json:"name"`
	Message string `json:"message"`
}

var (
	employeeNumberForm = regexp.MustCompile(`^\d{4,6}$`)
	emailForm          = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

type EmployeeFilters struct {
	Q      string             `json:"q"`
	Status models.AccessState `json:"status"`
	Group  int64              `json:"group"`
}

// accessState tells who is waiting with no code left that works. It takes the time of now.
const accessState = `case when workspace_members.access_state = 'waiting' and not exists (select 1 from access_codes
	where access_codes.workspace_id = workspace_members.workspace_id and access_codes.user_id = workspace_members.user_id
	and used_at is null and expires_at > ?) then 'expired' else workspace_members.access_state end`

func employees(actor *models.Actor) *db.Query {
	return db.Table("workspace_members").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).
		WhereNull("workspace_members.removed_at").
		WhereEq("workspace_members.role", models.RoleMessagesOnly)
}

func EmployeeCounts(ctx context.Context, actor *models.Actor) (map[models.AccessState]int, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	states, err := employees(actor).SelectRaw(accessState+" as access_state", date.Now(ctx)).
		Get[struct{ AccessState models.AccessState }](ctx)
	counts := map[models.AccessState]int{}
	for _, s := range states {
		counts[s.AccessState]++
	}

	return counts, err
}

func Employees(ctx context.Context, actor *models.Actor, filters EmployeeFilters, page pagination.Page) (*pagination.Paginator[Employee], error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	firstGroup := `(select %s from groups join group_members on group_members.group_id = groups.id
		where group_members.user_id = workspace_members.user_id and groups.workspace_id = workspace_members.workspace_id
		order by groups.name limit 1) as %s`
	now := date.Now(ctx)
	query := employees(actor).
		Join("users", "users.id", "=", "workspace_members.user_id").
		WhereRaw("strpos(lower(users.name || ' ' || coalesce(workspace_members.employee_number, '')), lower(?)) > 0", filters.Q).
		Select("workspace_members.id", "workspace_members.user_id", "users.name", "workspace_members.employee_number",
			"users.email", "workspace_members.blocked_at").
		SelectRaw(accessState+" as access_state", now).
		SelectRaw(fmt.Sprintf(firstGroup, "groups.id", "group_id")).
		SelectRaw(fmt.Sprintf(firstGroup, "groups.name", "group_name")).
		SelectRaw(`(select max(created_at) from access_codes where access_codes.workspace_id = workspace_members.workspace_id
			and access_codes.user_id = workspace_members.user_id) as code_sent_at`).
		OrderBy("users.name").OrderBy("workspace_members.id")
	if filters.Status != "" {
		query = query.WhereRaw("("+accessState+") = ?", now, filters.Status)
	}
	if filters.Group != 0 {
		query = query.WhereIn("workspace_members.user_id", db.Table("group_members").Select("user_id").WhereEq("group_id", filters.Group))
	}

	return query.Paginate[Employee](ctx, page)
}

func AddEmployees(ctx context.Context, actor *models.Actor, groupID int64, lines []NewEmployee) ([]string, []LineError, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, nil, err
	}
	if groupID != 0 {
		if _, err := groups.Find(ctx, actor, groupID); err != nil {
			return nil, nil, err
		}
	}
	valid, failed, err := checkLines(ctx, actor.WorkspaceID, lines)
	if err != nil {
		return nil, nil, err
	}
	ws, err := model.Query[models.Workspace]().Find(ctx, actor.WorkspaceID)
	if err != nil {
		return nil, nil, err
	}

	added, err := db.TransactionValue(ctx, func(ctx context.Context) ([]string, error) {
		names := make([]string, 0, len(valid))
		ids := make([]int64, 0, len(valid))
		for _, line := range valid {
			user, err := model.Query[models.User]().WhereEq("email", line.Email).First(ctx)
			if db.IsNotFound(err) {
				user = models.User{Name: line.Name, Email: line.Email}
				err = model.Create(ctx, &user)
			}
			if err != nil {
				return nil, err
			}
			member, err := enroll(ctx, actor.WorkspaceID, user.ID, line.EmployeeNumber)
			if err != nil {
				return nil, err
			}
			if err := issue(ctx, &ws, member, &user); err != nil {
				return nil, err
			}
			names = append(names, user.Name)
			ids = append(ids, user.ID)
		}
		if groupID != 0 && len(ids) > 0 {
			if _, err := groups.AddMembers(ctx, actor, groupID, ids); err != nil {
				return nil, err
			}
		}
		if len(ids) > 0 {
			if err := event.Dispatch(broadcast.ToOthers(ctx), events.MemberChanged{Workspace: ws.Slug}); err != nil {
				return nil, err
			}
		}

		return names, access.Audit(ctx, actor, "employees.added", "workspace", actor.WorkspaceID, map[string]any{"count": len(ids)})
	})

	return added, failed, err
}

func enroll(ctx context.Context, workspaceID, userID int64, number string) (*models.WorkspaceMember, error) {
	values := db.Values{
		"role": models.RoleMessagesOnly, "title": lang.In(lang.General(ctx), "Employee"), "employee_number": number,
		"access_state": models.AccessWaiting, "blocked_at": nil, "removed_at": nil,
	}
	member, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", workspaceID).WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		member = models.WorkspaceMember{WorkspaceID: workspaceID, UserID: userID, Role: models.RoleMessagesOnly}
		if err := model.Create(ctx, &member); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	return &member, model.Update(ctx, &member, values)
}

func NewCode(ctx context.Context, actor *models.Actor, id int64) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := findEmployee(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if member.AccessState == models.AccessBlocked {
			return nil, auth.Deny(lang.T(ctx, "Unblock their access before sending a code."))
		}
		ws, err := model.Query[models.Workspace]().Find(ctx, actor.WorkspaceID)
		if err != nil {
			return nil, err
		}
		if err := issue(ctx, &ws, member, user); err != nil {
			return nil, err
		}

		return user, access.Audit(ctx, actor, "access_code.issued", "workspace_member", member.ID, nil)
	})
}

func Block(ctx context.Context, actor *models.Actor, id int64) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := findEmployee(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if member.AccessState == models.AccessBlocked {
			return user, nil
		}
		if err := model.Update(ctx, member, db.Values{"access_state": models.AccessBlocked, "blocked_at": date.Now(ctx)}); err != nil {
			return nil, err
		}
		if err := identity.VoidAccessCodes(ctx, actor.WorkspaceID, user.ID); err != nil {
			return nil, err
		}
		if _, err := identity.InvalidateSessions(ctx, user.ID); err != nil {
			return nil, err
		}
		if err := event.Dispatch(ctx, events.AccessRevoked{UserID: user.ID}); err != nil {
			return nil, err
		}

		return user, access.Audit(ctx, actor, "member.blocked", "workspace_member", member.ID, nil)
	})
}

func Unblock(ctx context.Context, actor *models.Actor, id int64) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := findEmployee(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if member.AccessState != models.AccessBlocked {
			return user, nil
		}
		state := models.AccessActive
		if member.LastSeenAt == nil {
			state = models.AccessWaiting
		}
		if err := model.Update(ctx, member, db.Values{"access_state": state, "blocked_at": nil}); err != nil {
			return nil, err
		}

		return user, access.Audit(ctx, actor, "member.unblocked", "workspace_member", member.ID, nil)
	})
}

func findEmployee(ctx context.Context, actor *models.Actor, id int64) (*models.WorkspaceMember, *models.User, error) {
	member, user, err := Find(ctx, actor, id)
	if err != nil {
		return nil, nil, err
	}
	if member.Role != models.RoleMessagesOnly {
		return nil, nil, auth.DenyAsNotFound()
	}

	return member, user, auth.AuthorizeFor(ctx, actor, policies.ManageMember(member))
}

func issue(ctx context.Context, ws *models.Workspace, member *models.WorkspaceMember, user *models.User) error {
	code, err := identity.IssueAccessCode(ctx, ws.ID, member.UserID)
	if err != nil {
		return err
	}

	settings, err := platform.Settings(ctx)
	if err != nil {
		return err
	}
	brand, err := platform.Brand(ctx, user)
	if err != nil {
		return err
	}

	return mail.To(user).Queue(ctx, mails.AccessCode{Brand: brand, Code: code, Workspace: ws.Name, Days: settings.CodeDays, Link: urls.To(ctx, "/login/code")})
}

func checkLines(ctx context.Context, workspaceID int64, lines []NewEmployee) ([]NewEmployee, []LineError, error) {
	numbers := make([]string, 0, len(lines))
	emails := make([]string, 0, len(lines))
	for i, line := range lines {
		line = NewEmployee{Name: neutralize(line.Name), EmployeeNumber: neutralize(line.EmployeeNumber), Email: strings.ToLower(neutralize(line.Email))}
		line.Name = strings.Join(strings.Fields(line.Name), " ")
		lines[i] = line
		numbers = append(numbers, line.EmployeeNumber)
		emails = append(emails, line.Email)
	}
	// A removed member keeps their number, for when they come back: the unique index counts them.
	taken, err := db.Table("workspace_members").Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", workspaceID).WhereIn("workspace_members.employee_number", numbers).
		Select("workspace_members.employee_number", "users.email", "workspace_members.removed_at").
		Get[struct {
		EmployeeNumber string
		Email          string
		RemovedAt      *time.Time
	}](ctx)
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	returning := map[string]string{}
	for _, t := range taken {
		if t.RemovedAt != nil {
			returning[t.EmployeeNumber] = t.Email
		} else {
			seen[t.EmployeeNumber] = true
		}
	}
	here, err := db.Table("users").Join("workspace_members", "workspace_members.user_id", "=", "users.id").
		WhereEq("workspace_members.workspace_id", workspaceID).WhereNull("workspace_members.removed_at").
		WhereIn("users.email", emails).Pluck[string](ctx, "users.email")
	if err != nil {
		return nil, nil, err
	}
	present := map[string]bool{}
	for _, e := range here {
		present[e] = true
	}

	superadmins, err := model.Query[models.User]().WhereEq("superadmin", true).WhereIn("email", emails).Pluck[string](ctx, "email")
	if err != nil {
		return nil, nil, err
	}

	var valid []NewEmployee
	var failed []LineError
	for i, line := range lines {
		message := ""
		switch {
		case len(strings.Fields(line.Name)) < 2 || len(line.Name) > 255:
			message = "Needs a first and last name."
		case !employeeNumberForm.MatchString(line.EmployeeNumber):
			message = "Employee numbers have 4 to 6 digits."
		case line.Email == "":
			message = "Enter the person's e-mail: the code goes there."
		case len(line.Email) > 255 || !emailForm.MatchString(line.Email):
			message = "Invalid e-mail."
		case slices.Contains(superadmins, line.Email):
			message = "This e-mail can't be used."
		case seen[line.EmployeeNumber], returning[line.EmployeeNumber] != "" && returning[line.EmployeeNumber] != line.Email:
			message = "This employee number is already in use."
		case present[line.Email]:
			message = "Already in the workspace."
		}
		if message != "" {
			failed = append(failed, LineError{Line: i + 1, Name: line.Name, Message: lang.T(ctx, message)})
			continue
		}
		seen[line.EmployeeNumber] = true
		present[line.Email] = true
		valid = append(valid, line)
	}

	return valid, failed, nil
}

func neutralize(cell string) string {
	return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(cell), "=+-@\t\r"))
}
