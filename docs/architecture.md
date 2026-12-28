# Architecture

Pauta is one Go application that renders React pages through Inertia. The site has no JSON API of its own (the apps have [a small one](api.md)): a handler returns a page and its data, and the browser swaps the page without reloading.

```mermaid
flowchart LR
    B[Browser or app] -->|pages and actions| A[App]
    B <-->|events| R[Reverb]
    B -->|signed upload and download| S[(S3 bucket)]
    A --> P[(Postgres)]
    A --> S
    A -->|broadcast| R
    W[Queue worker] --> P
    W --> S
    W -->|e-mail| M[SMTP]
```

Postgres also holds the sessions, the cache and the queue, so there is no Redis to run.

## Where things live

| Folder | What it holds |
| --- | --- |
| `routes/` | Every URL, and who may listen to each WebSocket channel |
| `security/` | Middleware and login: response headers, sessions, workspace and admin checks |
| `handlers/` | One package per resource. Validates the input, calls a service, answers |
| `services/` | The rules, by domain. All writes happen here |
| `policies/` | Who may do what, as small functions the services call |
| `models/` | Tables and the few queries everybody must share |
| `events/` | What goes out in real time |
| `jobs/`, `commands/`, `mails/` | Queue, console and schedule, e-mails |
| `support/` | Helpers that know nothing of the domain: images and CSV |
| `resources/js/` | Pages, components and browser code |
| `client/` | The [desktop and phone app](apps.md), a Go module of its own |
| `deploy/` | The [self-hosted](self-hosting.md) server |

`bootstrap/app.go` connects all of it.

## A request, from start to end

Sending a message goes like this:

1. `routes/web.go` sends `POST /w/{ws}/c/{id}/messages` through `auth.Authenticate` and `security.ResolveWorkspace`.
2. `ResolveWorkspace` confirms that the person is in the workspace and loads an **actor**: who they are there, their role and permissions.
3. `handlers/messages` validates the body and calls `messaging.Send`.
4. `messaging.Send` confirms that the actor is in the conversation. In one transaction it saves the message, its files and mentions, and clears the draft.
5. An event goes out, and the other browsers reload the conversation.

Services check permissions themselves, with the actor they are given. A job or a command goes through the same checks as a page.

## Access

A person has one account and one `workspace_members` row per workspace. Two rules matter everywhere:

- **The role in effect is the broadest** of the person's own and those of their groups. Use `access.LoadActor` or `access.EffectiveRole`, never `member.Role` alone.
- **Removing keeps the row**, with `removed_at` set. Read members through `models.ActiveMembers()`, or `models.AdmittedMembers()` when they must also be able to get in: not waiting, not blocked, and in a workspace that isn't suspended.

What someone may not see answers 404, not 403, so its existence doesn't leak. A superadmin is outside all this: the account can't belong to a workspace.

## Login

Every login ends in `security.FinishLogin`, whether it began with a password, Google or an access code. It asks for a second step on a new browser, and always for administrators and superadmins.

- Codes are stored as an HMAC with `APP_KEY`; six digits are too few for a plain hash to hide.
- The authenticator app and its recovery codes are Laravel's own two-factor. The codes by e-mail, the login key and the choice of when to ask are Pauta's, so the app never calls `auth.Attempt`.
- Each user has a `session_epoch`. Raising it ends all their sessions at once, which is how removing or blocking someone takes effect.
- Failed logins count by e-mail and by IP. The attempt is counted before the password is checked, so many at once can't get past the limit.

## Real time

| Channel | Who listens | Carries |
| --- | --- | --- |
| `conversations.{id}` | Its members | A message was sent, edited, deleted, reacted to or pinned; who is typing |
| `users.{id}` | That person | Unread messages, mentions, lost access |
| `workspaces.{slug}` | Everyone in it | Who is online; people changed |

Events carry **IDs, never the message**. The browser then reloads what changed through the normal routes, which check access again. If WebSockets fail, the app still works after a reload.

The browser shows a message before the server confirms it, and queues it while offline. Each one has a `client_id`, unique per person, so sending it again never makes a second message.

## Files

1. The browser asks for an upload. The app checks the permission, declared type, size and space left, and answers with a signed URL valid for 10 minutes.
2. The browser sends the file straight to the bucket.
3. When the message is sent, the app copies the file to a path no signed URL can write to. On that copy, it confirms the declared size and reads the first bytes to detect the real type. The upload itself is deleted an hour later, when its URL has expired.
4. A download goes through the app, which checks access and redirects to a link valid for 5 minutes.

Uploads that no message took in 24 hours are deleted by the scheduler.

## Jobs

A job may run twice, so each one is written to be repeated safely: a direct message carries a key, and a photo already processed is skipped. Keep that in new jobs.

| Job | When |
| --- | --- |
| `DirectMessage` | An admin writes to people selected in a group |
| `ResizeAvatar` | Someone changes their photo |
| `DeleteAttachments` | A message with files is deleted |
| `DeleteUpload` | An hour after its file is sent or refused |
| `PurgeStaleUploads` | Every hour |
| `SendDigests` | Every 15 minutes |

E-mails are queued too.

## Search

Messages use Postgres full-text search with the rules of Portuguese, English and Spanish at once, so "entrega" also finds "entregas" and "delivery" finds "deliveries". Quotes search for a phrase and `or` accepts either term. Results only come from conversations the actor can read.

`messages.body_words` holds each message's words under the three languages' rules. Postgres generates it from `body` and the `messages_body_fulltext` index covers it, so neither the filter nor the ranking processes the text again.

A hyphen before a word or a phrase excludes it, as in `entrega -atrasou` or `entrega -"saem às"`. `services/search` separates the exclusions from the rest: a message must match the search in at least one language and no exclusion in any of them. With only exclusions, the newest messages come first.
