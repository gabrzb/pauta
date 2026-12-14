package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
	"app/services/access"
	"app/services/people"
	"app/services/workspaces"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	ws, err := workspaces.Create(ctx, &user, "Atlas Logística", []string{"projetos", "random"}, nil)
	if err != nil {
		return err
	}

	return employees(ctx, ws, &user)
}

// employees adds the prototype's field team. Their codes land in Mailpit:
// open one to try the first access.
func employees(ctx context.Context, ws *models.Workspace, owner *models.User) error {
	_, member, err := workspaces.Membership(ctx, ws.Slug, owner.ID)
	if err != nil {
		return err
	}
	actor, err := access.LoadActor(ctx, member)
	if err != nil {
		return err
	}
	_, _, err = people.AddEmployees(ctx, actor, 0, []people.NewEmployee{
		{Name: "Roberto Nunes", EmployeeNumber: "20431", Email: "roberto.nunes@example.com"},
		{Name: "Aline Costa", EmployeeNumber: "20311", Email: "aline.costa@example.com"},
		{Name: "Diego Martins", EmployeeNumber: "19554", Email: "diego.martins@example.com"},
		{Name: "Lucas Araújo", EmployeeNumber: "20902", Email: "lucas.araujo@example.com"},
	})

	return err
}
