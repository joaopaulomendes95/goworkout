# Manual checks

The things `make check` cannot prove. Run this list once before merging a UI change, with
`make dev` running and the browser devtools open.

## Without JavaScript

Devtools → Settings → Debugger → **Disable JavaScript**, then reload.

- [ ] **Register** at `/register` → redirects to `/login?registered=true`.
- [ ] **Log in** → redirects to `/today` and a session cookie is set.
- [ ] **Add a task** on Today or Tasks → saved and shown in the list.
- [ ] **Change status** with the To do / In progress / Done buttons → saved after reload.
- [ ] **Edit details** → change title, due date, priority, project, label or recurrence and save.
- [ ] **Delete task** → deletes immediately (the confirmation dialog is an enhancement).
- [ ] **Projects & labels** at `/projects` → create, edit and delete rows.
- [ ] **Profile** at `/profile` shows the current values and saving changes the row.

## Dialog and theme

- [ ] Clicking **Delete task** opens the confirmation dialog; Cancel closes it and deletes nothing.
- [ ] Confirming **Delete task** removes the card.
- [ ] The theme button switches light/dark, persists across reload and is respected on first paint.

## Validation

- [ ] Submit a task with an empty title → the error appears under the title field, focus moves to it.
- [ ] Submit a due date manually in an invalid format → the error points at the due date field.
- [ ] A blurred invalid login field gets `aria-invalid="true"` and a described-by message.
- [ ] Project/label names over 100 characters are rejected with a field error.

## Views

- [ ] Today shows overdue, due today, next 7 days and done-today sections with accurate counts.
- [ ] Tasks has List and Board views; the Board shows To do / In progress / Done columns.
- [ ] Completing a recurring task advances its due date and keeps it open.
- [ ] At 360 px the sidebar is replaced by the mobile header and horizontally scrollable nav.
- [ ] Navigating between pages cross-fades once; with reduced motion it is instant.

## What to check when this fails

- Remote form field names carry the form id (`title/<id>/addTask`); a 500 mentioning
  `form_field_unbound` means a field was posted under the wrong name.
- The no-JavaScript flows can be reproduced with `curl` by copying the `action` and `name`
  attributes straight from the rendered HTML and sending `Accept: text/html` (SvelteKit treats a
  `*/*` POST as an action-JSON request and returns 405).
- `make itest` uses the PostgreSQL database from `make dev`; it runs the TaskNest migration and
  ownership checks.
