package people

import (
	"context"
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/events"
	"app/mails"
	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/groups"
	"app/services/identity"
)

// Employee is a row of the Funcionários page: a Só mensagens member.
type Employee struct {
	ID             int64              `json:"id"`
	UserID         int64              `json:"user_id"`
	Name           string             `json:"name"`
	EmployeeNumber *string            `json:"employee_number"`
	ContactEmail   *string            `json:"contact_email"`
	AccessState    models.AccessState `json:"access_state"`
	BlockedAt      *time.Time         `json:"blocked_at"`
	GroupID        *int64             `json:"group_id"`
	GroupName      *string            `json:"group_name"`
	// CodeSentAt is the last code's; CodeExpiresAt the pending one's, if any.
	CodeSentAt    *time.Time `json:"code_sent_at"`
	CodeExpiresAt *time.Time `json:"code_expires_at"`
}

// NewEmployee is one line of "Adicionar funcionários": the e-mail is optional.
type NewEmployee struct {
	Name           string `json:"name"`
	EmployeeNumber string `json:"employee_number"`
	Email          string `json:"email"`
}

// IssuedCode is a code as the admin sees it, once.
type IssuedCode struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Emailed bool   `json:"emailed"`
}

// LineError is a line of the list that wasn't added, and why.
type LineError struct {
	Line    int    `json:"line"`
	Name    string `json:"name"`
	Message string `json:"message"`
}

var (
	employeeNumberForm = regexp.MustCompile(`^\d{4,6}$`)
	emailForm          = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

// Employees lists the workspace's Só mensagens members, by name. A waiting
// member whose code ran out, or was voided, shows as expired.
func Employees(ctx context.Context, actor *models.Actor) ([]Employee, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	firstGroup := `(select %s from groups join group_members on group_members.group_id = groups.id
		where group_members.user_id = workspace_members.user_id and groups.workspace_id = workspace_members.workspace_id
		order by groups.name limit 1) as %s`
	codes := `(select %s(%s) from access_codes where access_codes.workspace_id = workspace_members.workspace_id
		and access_codes.user_id = workspace_members.user_id %s) as %s`
	list, err := db.Table("workspace_members").
		Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).
		WhereNull("workspace_members.removed_at").
		WhereEq("workspace_members.role", models.RoleMessagesOnly).
		Select("workspace_members.id", "workspace_members.user_id", "users.name", "workspace_members.employee_number",
			"workspace_members.contact_email", "workspace_members.access_state", "workspace_members.blocked_at").
		SelectRaw(fmt.Sprintf(firstGroup, "groups.id", "group_id")).
		SelectRaw(fmt.Sprintf(firstGroup, "groups.name", "group_name")).
		SelectRaw(fmt.Sprintf(codes, "max", "created_at", "", "code_sent_at")).
		SelectRaw(fmt.Sprintf(codes, "max", "expires_at", "and used_at is null", "code_expires_at")).
		OrderBy("users.name").
		Get[Employee](ctx)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	for i, e := range list {
		if e.AccessState == models.AccessWaiting && (e.CodeExpiresAt == nil || !now.Before(*e.CodeExpiresAt)) {
			list[i].AccessState = models.AccessExpired
		}
	}

	return list, nil
}

// AddEmployees adds each valid line as a Só mensagens member waiting for
// their first access, puts them in groupID (0 for none) and gives each a
// code, e-mailed to whoever has an e-mail. Invalid lines are reported, not
// added, and don't stop the others.
func AddEmployees(ctx context.Context, actor *models.Actor, groupID int64, lines []NewEmployee) ([]IssuedCode, []LineError, error) {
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

	issued, err := db.TransactionValue(ctx, func(ctx context.Context) ([]IssuedCode, error) {
		issued := make([]IssuedCode, 0, len(valid))
		ids := make([]int64, 0, len(valid))
		for _, line := range valid {
			user := models.User{Name: line.Name, Email: strings.ToLower(rand.Text()) + "@" + models.EmployeeEmailDomain}
			if err := model.Create(ctx, &user); err != nil {
				return nil, err
			}
			member := models.WorkspaceMember{
				WorkspaceID: actor.WorkspaceID, UserID: user.ID, Role: models.RoleMessagesOnly, Title: "Funcionário",
				EmployeeNumber: &line.EmployeeNumber, ContactEmail: optional(line.Email), AccessState: models.AccessWaiting,
			}
			if err := model.Create(ctx, &member); err != nil {
				return nil, err
			}
			code, err := issue(ctx, &ws, &member, user.Name, true)
			if err != nil {
				return nil, err
			}
			issued = append(issued, code)
			ids = append(ids, user.ID)
		}
		if groupID != 0 && len(ids) > 0 {
			if _, err := groups.AddMembers(ctx, actor, groupID, ids); err != nil {
				return nil, err
			}
		}

		return issued, access.Audit(ctx, actor, "employees.added", "workspace", actor.WorkspaceID, map[string]any{"count": len(ids)})
	})

	return issued, failed, err
}

// NewCode gives employee id a new code, voiding the last one, and e-mails it
// when send is set and they have an e-mail. A blocked employee gets none.
func NewCode(ctx context.Context, actor *models.Actor, id int64, send bool) (IssuedCode, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (IssuedCode, error) {
		member, user, err := findEmployee(ctx, actor, id)
		if err != nil {
			return IssuedCode{}, err
		}
		if member.AccessState == models.AccessBlocked {
			return IssuedCode{}, auth.Deny("Desbloqueie o acesso antes de gerar um código.")
		}
		ws, err := model.Query[models.Workspace]().Find(ctx, actor.WorkspaceID)
		if err != nil {
			return IssuedCode{}, err
		}
		code, err := issue(ctx, &ws, member, user.Name, send)
		if err != nil {
			return IssuedCode{}, err
		}

		return code, access.Audit(ctx, actor, "access_code.issued", "workspace_member", member.ID, map[string]any{"emailed": code.Emailed})
	})
}

// Block shuts employee id out at once: their sessions end everywhere and their
// code stops working. Their messages stay.
func Block(ctx context.Context, actor *models.Actor, id int64) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := findEmployee(ctx, actor, id)
		if err != nil {
			return nil, err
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

// Unblock lets employee id back in: active if they ever came in, otherwise
// waiting for a new code.
func Unblock(ctx context.Context, actor *models.Actor, id int64) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		member, user, err := findEmployee(ctx, actor, id)
		if err != nil {
			return nil, err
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

// findEmployee is Find for a Só mensagens member the actor may manage.
func findEmployee(ctx context.Context, actor *models.Actor, id int64) (*models.WorkspaceMember, *models.User, error) {
	member, user, err := Find(ctx, actor, id)
	if err != nil {
		return nil, nil, err
	}
	if member.Role != models.RoleMessagesOnly {
		return nil, nil, auth.DenyAsNotFound()
	}

	return member, user, auth.AuthorizeFor(ctx, actor, policies.ManageAccess(member))
}

func issue(ctx context.Context, ws *models.Workspace, member *models.WorkspaceMember, name string, send bool) (IssuedCode, error) {
	emailed := send && member.ContactEmail != nil
	via := "impresso"
	if emailed {
		via = "email"
	}
	code, err := identity.IssueAccessCode(ctx, ws.ID, member.UserID, via)
	if err != nil {
		return IssuedCode{}, err
	}
	if emailed {
		msg := mails.AccessCode{Code: code, Workspace: ws.Name, Link: urls.To(ctx, "/login/code")}
		if err := mail.To(mail.Addr(*member.ContactEmail, name)).Queue(ctx, msg); err != nil {
			return IssuedCode{}, err
		}
	}

	return IssuedCode{Name: name, Code: code, Emailed: emailed}, nil
}

// checkLines splits lines into the ones to add and the errors of the rest,
// numbered from 1. Cells lose a leading =, +, - or @, so a pasted formula is
// only text.
func checkLines(ctx context.Context, workspaceID int64, lines []NewEmployee) ([]NewEmployee, []LineError, error) {
	numbers := make([]string, 0, len(lines))
	for i, line := range lines {
		line = NewEmployee{Name: neutralize(line.Name), EmployeeNumber: neutralize(line.EmployeeNumber), Email: strings.ToLower(neutralize(line.Email))}
		line.Name = strings.Join(strings.Fields(line.Name), " ")
		lines[i] = line
		numbers = append(numbers, line.EmployeeNumber)
	}
	// A removed member keeps their number: the unique index counts them.
	taken, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", workspaceID).WhereIn("employee_number", numbers).
		Pluck[string](ctx, "employee_number")
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	for _, n := range taken {
		seen[n] = true
	}

	var valid []NewEmployee
	var failed []LineError
	for i, line := range lines {
		message := ""
		switch {
		case len(strings.Fields(line.Name)) < 2 || len(line.Name) > 255:
			message = "Precisa de nome e sobrenome."
		case !employeeNumberForm.MatchString(line.EmployeeNumber):
			message = "A matrícula tem de 4 a 6 dígitos."
		case line.Email != "" && (len(line.Email) > 255 || !emailForm.MatchString(line.Email)):
			message = "E-mail inválido."
		case seen[line.EmployeeNumber]:
			message = "Matrícula já cadastrada."
		}
		if message != "" {
			failed = append(failed, LineError{Line: i + 1, Name: line.Name, Message: message})
			continue
		}
		seen[line.EmployeeNumber] = true
		valid = append(valid, line)
	}

	return valid, failed, nil
}

func neutralize(cell string) string {
	return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(cell), "=+-@\t\r"))
}

func optional(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
