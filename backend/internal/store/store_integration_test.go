package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/joaopaulomendes95/goworkout/internal/database"
	"github.com/joaopaulomendes95/goworkout/internal/tokens"
	"github.com/joaopaulomendes95/goworkout/migrations"
)

// TestTaskNestOwnership needs a real Postgres. Run it with
// `make itest` (GOWORKOUT_TEST_DB=1) after `make dev`.
func TestTaskNestOwnership(t *testing.T) {
	if os.Getenv("GOWORKOUT_TEST_DB") == "" {
		t.Skip("set GOWORKOUT_TEST_DB=1 and start the database to run")
	}

	db := database.New().GetDB()
	if err := db.Ping(); err != nil {
		t.Fatalf("database not reachable: %v", err)
	}
	if err := database.MigrateFS(db, migrations.FS, "."); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	users := NewPostgresUserStore(db)
	projects := NewPostgresProjectStore(db)
	labels := NewPostgresLabelStore(db)
	tasks := NewPostgresTaskStore(db)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	newUser := func(name string) *User {
		user := &User{Username: name + suffix, Email: name + suffix + "@test.local"}
		if err := user.PasswordHash.Set("password123"); err != nil {
			t.Fatal(err)
		}
		if err := users.CreateUser(user); err != nil {
			t.Fatalf("create user: %v", err)
		}
		t.Cleanup(func() { db.Exec("DELETE FROM users WHERE id = $1", user.ID) })
		return user
	}

	owner := newUser("owner")
	other := newUser("other")
	project := &Project{UserID: owner.ID, Name: "Home", Color: "#6366F1"}
	if err := projects.CreateProject(project); err != nil {
		t.Fatalf("create project: %v", err)
	}
	label := &Label{UserID: owner.ID, Name: "Errands", Color: "#10B981"}
	if err := labels.CreateLabel(label); err != nil {
		t.Fatalf("create label: %v", err)
	}
	due := "2030-02-01"
	created, err := tasks.CreateTask(&Task{
		UserID:     owner.ID,
		ProjectID:  &project.ID,
		Title:      "Pay rent",
		Priority:   "high",
		DueDate:    &due,
		Recurrence: "monthly",
		LabelIDs:   []int{label.ID},
		Status:     "todo",
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	// Another user must not read or change the task, project or label.
	if got, err := tasks.GetTaskByID(created.ID, other.ID); err != nil || got != nil {
		t.Fatalf("other user read task: %+v, %v", got, err)
	}
	stolen := *created
	stolen.UserID = other.ID
	stolen.ProjectID = nil
	stolen.Title = "stolen"
	if err := tasks.UpdateTask(&stolen); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("other user update returned %v, want sql.ErrNoRows", err)
	}
	if err := tasks.DeleteTask(created.ID, other.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("other user delete returned %v, want sql.ErrNoRows", err)
	}
	if err := projects.DeleteProject(project.ID, other.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("other user deleted project: %v", err)
	}
	if err := labels.DeleteLabel(label.ID, other.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("other user deleted label: %v", err)
	}

	// The owner reads the task with its project and labels.
	got, err := tasks.GetTaskByID(created.ID, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Title != "Pay rent" || got.ProjectID == nil || *got.ProjectID != project.ID || len(got.LabelIDs) != 1 || got.LabelIDs[0] != label.ID {
		t.Fatalf("owner task came back as %+v", got)
	}

	// A second task and a page of one: the newest due date wins.
	second := &Task{UserID: owner.ID, Title: "Call bank", Priority: "low", Recurrence: "none", Status: "todo"}
	if _, err := tasks.CreateTask(second); err != nil {
		t.Fatalf("create second task: %v", err)
	}
	page, err := tasks.GetTasksForUser(owner.ID, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID != created.ID {
		t.Fatalf("page came back as %+v", page)
	}

	// Completing the recurring task advances its due date instead of marking it done.
	updated, err := tasks.SetTaskStatus(created.ID, owner.ID, "done", time.Now().UTC(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if updated == nil || updated.Status != "todo" || updated.DueDate == nil || *updated.DueDate != "2030-03-01" {
		t.Fatalf("recurring task after complete: %+v", updated)
	}
	if _, err := tasks.SetTaskStatus(second.ID, owner.ID, "done", time.Now().UTC(), nil); err != nil {
		t.Fatal(err)
	}
	if done, err := tasks.GetTaskByID(second.ID, owner.ID); err != nil || done == nil || done.Status != "done" || done.CompletedAt == nil {
		t.Fatalf("completed task: %+v, %v", done, err)
	}

	// A legacy row with NULL bio still logs in and authenticates.
	nullBio := newUser("nullbio")
	if _, err := db.Exec("UPDATE users SET bio = NULL WHERE id = $1", nullBio.ID); err != nil {
		t.Fatalf("null bio: %v", err)
	}
	reloadedNullBio, err := users.GetUserByUsername(nullBio.Username)
	if err != nil || reloadedNullBio == nil || reloadedNullBio.Bio != "" {
		t.Fatalf("null bio user: %+v, %v", reloadedNullBio, err)
	}
	nullBioToken, err := NewPostgresTokenStore(db).CreateNewToken(nullBio.ID, time.Hour, tokens.ScopeAuth)
	if err != nil {
		t.Fatalf("null bio token: %v", err)
	}
	authedNullBio, err := users.GetUserToken(tokens.ScopeAuth, nullBioToken.PlainText)
	if err != nil || authedNullBio == nil || authedNullBio.Bio != "" {
		t.Fatalf("null bio auth: %+v, %v", authedNullBio, err)
	}

	// Two tasks and page sizes of one: offset pages through the list.
	offsetPage, err := tasks.GetTasksForUser(owner.ID, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(offsetPage) != 1 || offsetPage[0].ID != second.ID {
		t.Fatalf("offset page came back as %+v", offsetPage)
	}

	// A stale completion is refused instead of advancing the wrong occurrence.
	staleDue := "2030-01-01"
	if _, err := tasks.SetTaskStatus(created.ID, owner.ID, "done", time.Now().UTC(), &staleDue); !errors.Is(err, ErrDueDateMismatch) {
		t.Fatalf("stale completion returned %v, want ErrDueDateMismatch", err)
	}

	// Monthly tasks keep their intended day after a short month.
	monthEndDue := "2030-01-31"
	monthEnd, err := tasks.CreateTask(&Task{
		UserID:     owner.ID,
		Title:      "Month end",
		Priority:   "medium",
		DueDate:    &monthEndDue,
		Recurrence: "monthly",
		Status:     "todo",
	})
	if err != nil {
		t.Fatalf("create month end task: %v", err)
	}
	afterJan, err := tasks.SetTaskStatus(monthEnd.ID, owner.ID, "done", time.Date(2030, 1, 31, 0, 0, 0, 0, time.UTC), nil)
	if err != nil || afterJan == nil || afterJan.DueDate == nil || *afterJan.DueDate != "2030-02-28" {
		t.Fatalf("month end after Jan: %+v, %v", afterJan, err)
	}
	editedMonthEnd := *afterJan
	editedMonthEnd.Title = "Month end edited"
	if err := tasks.UpdateTask(&editedMonthEnd); err != nil {
		t.Fatalf("edit clamped month end task: %v", err)
	}
	afterFeb, err := tasks.SetTaskStatus(monthEnd.ID, owner.ID, "done", time.Date(2030, 2, 28, 0, 0, 0, 0, time.UTC), nil)
	if err != nil || afterFeb == nil || afterFeb.DueDate == nil || *afterFeb.DueDate != "2030-03-31" {
		t.Fatalf("month end after Feb: %+v, %v", afterFeb, err)
	}
	moved := *afterFeb
	movedDue := "2030-03-15"
	moved.DueDate = &movedDue
	if err := tasks.UpdateTask(&moved); err != nil {
		t.Fatalf("re-anchor month end task: %v", err)
	}
	afterMove, err := tasks.SetTaskStatus(monthEnd.ID, owner.ID, "done", time.Date(2030, 3, 15, 0, 0, 0, 0, time.UTC), nil)
	if err != nil || afterMove == nil || afterMove.DueDate == nil || *afterMove.DueDate != "2030-04-15" {
		t.Fatalf("month end after move: %+v, %v", afterMove, err)
	}

	undated, err := tasks.CreateTask(&Task{
		UserID:     owner.ID,
		Title:      "Undated monthly",
		Priority:   "medium",
		Recurrence: "monthly",
		Status:     "todo",
	})
	if err != nil {
		t.Fatalf("create undated monthly task: %v", err)
	}
	undatedFeb, err := tasks.SetTaskStatus(undated.ID, owner.ID, "done", time.Date(2030, 1, 31, 0, 0, 0, 0, time.UTC), nil)
	if err != nil || undatedFeb == nil || undatedFeb.DueDate == nil || *undatedFeb.DueDate != "2030-02-28" {
		t.Fatalf("undated monthly after Jan: %+v, %v", undatedFeb, err)
	}
	undatedMar, err := tasks.SetTaskStatus(undated.ID, owner.ID, "done", time.Date(2030, 2, 28, 0, 0, 0, 0, time.UTC), nil)
	if err != nil || undatedMar == nil || undatedMar.DueDate == nil || *undatedMar.DueDate != "2030-03-31" {
		t.Fatalf("undated monthly after Feb: %+v, %v", undatedMar, err)
	}

	// Updating a user writes the new values and bumps updated_at.
	owner.Bio = "updated bio"
	if err := users.UpdateUser(owner); err != nil {
		t.Fatalf("update user: %v", err)
	}
	reloaded, err := users.GetUserByUsername(owner.Username)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded == nil || reloaded.Bio != "updated bio" || !reloaded.UpdatedAt.After(owner.CreatedAt) {
		t.Fatalf("user did not keep the update: %+v", reloaded)
	}

	// Deleting the project leaves the task in place with no project.
	if err := projects.DeleteProject(project.ID, owner.ID); err != nil {
		t.Fatal(err)
	}
	after, err := tasks.GetTaskByID(created.ID, owner.ID)
	if err != nil || after == nil || after.ProjectID != nil {
		t.Fatalf("task after project delete: %+v, %v", after, err)
	}
	if err := tasks.DeleteTask(created.ID, owner.ID); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
}
