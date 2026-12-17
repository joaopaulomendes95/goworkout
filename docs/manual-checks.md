# Manual checks

The things `make check` cannot prove. Run this list once before merging a UI change, with
`make dev` running and the browser devtools open.

## Without JavaScript

Devtools → Settings → Debugger → **Disable JavaScript**, then reload.

- [ ] **Register** at `/register` → redirects to `/login?registered=true`, row lands in `users`.
- [ ] **Log in** → redirects to `/workouts` and a session cookie is set.
- [ ] **Add a workout** with two entries → saved, list shows it after the redirect.
- [ ] **Delete** a workout → deletes immediately (no dialog — the confirmation is an enhancement).
- [ ] **Profile** at `/profile` shows the current username, email, and bio in the inputs, and
      saving changes the row in `users` (not an empty-submit validation error).

## Dialog (delete confirmation, JavaScript on)

- [ ] Clicking **Delete** opens the dialog with focus on **Cancel**.
- [ ] `Esc` closes it and nothing is deleted.
- [ ] Clicking the backdrop closes it and nothing is deleted.
- [ ] **Cancel** returns focus to the Delete button.
- [ ] **Delete** in the dialog removes the workout and the card disappears.

## Workout entries (JavaScript on)

- [ ] Add a workout with three entry rows, give them distinct values, remove the middle row →
      the remaining rows keep their own values and are renumbered Entry 1 / Entry 2.
- [ ] Submit a row with neither reps nor duration → the error appears under the field, focus
      moves to the first invalid control, and the form keeps what was typed.

## Validation

- [ ] Submit the login form empty → focus moves to the username field (native validation).
- [ ] Type one character in a username with `minlength`, blur → the field turns red
      (`:user-invalid`) **and** `aria-invalid="true"` appears in devtools; its validation message
      is listed in `aria-describedby`.
- [ ] Fix it → the red goes away, `aria-invalid` flips to `"false"`, and the message is removed
      from `aria-describedby`.
- [ ] With a screen reader (or the accessibility pane's live region), a blurred invalid field is
      announced once, not on every keystroke.
- [ ] Submit registration with an empty username → the error appears under the field once, not
      also in a top banner.

## Site menu

- [ ] At 360 px the header shows the brand and a **Menu** button; the button opens the link list.
- [ ] The list stays inside the viewport and scrolls if needed.
- [ ] At 1200 px the same links sit inline and the **Menu** button is gone.
- [ ] The current page is underlined and announced as current, in both layouts.

## Page transitions

- [ ] Navigating between pages cross-fades once.
- [ ] With the OS/browser set to **reduce motion**, navigation is instant.

## Error boundary

- [ ] Temporarily `throw new Error('boom')` at the top of `WorkoutCard`'s markup → the list area
      shows the fallback with **Try again**, the rest of the page still works. Revert.

## What to check when this fails

- Remote form field names carry the form id (`username/<id>/updateProfile`); a 500 mentioning
  `form_field_unbound` means a field was posted under the wrong name.
- The no-JavaScript flows can be reproduced with `curl` by copying the `action` and `name`
  attributes straight from the rendered HTML and sending `Accept: text/html` (SvelteKit treats a
  `*/*` POST as an action-JSON request and returns 405).
