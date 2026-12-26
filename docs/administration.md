# Administration

There are two different roles:

- an **administrator** looks after one workspace: people, groups and permissions;
- a **superadmin** looks after the platform: creates workspaces, sets limits and configures e-mail. They can't get into any workspace or read messages through Pauta.

Whoever installs the server should read [Self-hosting](self-hosting.md).

The interface is in Brazilian Portuguese, so this guide names buttons and pages as they appear on screen, with the meaning beside them.

## Run a workspace

### Access profiles

A profile sets what each person can do. These are the defaults of a new workspace:

| Permission | Só mensagens (messages only) | Convidado (guest) | Membro (member) |
| --- | --- | --- | --- |
| Send and reply to messages | always | always | always |
| Send attachments | yes | yes | yes |
| React to messages | yes | yes | yes |
| Edit and delete their own messages | no | yes | yes |
| Start a DM with anyone | no | yes | yes |
| Browse and join public channels | no | no | yes |
| Create channels | no | no | yes |
| Pin messages and use `@canal` | no | no | yes |
| See the people directory | no | no | yes |

- **Só mensagens** is for field teams, who chat in their own group's channels.
- **Convidado** is for outside partners, only in the channels they are added to.
- **Membro** is for the office team.
- **Administrador** can do everything. Each person administers one workspace at most.
- **Proprietária** (owner) has the same powers and can't be demoted or removed. New workspaces start with administrators only.

You change the first three in **Perfis de acesso** (access profiles). A change applies to everyone with that profile. Even with the permission on, Convidado and Só mensagens don't browse public channels.

People in a group also get the group's profile. **The broader of the two always applies.** A Membro in an Administrador group is an administrator; to take that away, remove them from the group.

### Invite people

In **Membros > Convidar pessoas** (members, invite people) you send invites by e-mail or copy the workspace's link.

- People with an e-mail on the company's domain join as **Membro**; everyone else, as **Convidado**. The domain comes from the first administrator's e-mail. If that is a free service, such as Gmail, everyone joins as Convidado.
- An e-mail invite works for that address only, and once. The link works for anyone who has it.
- Invites are valid for 7 days, unless the superadmin changed it.

### Add employees

Use **Funcionários** (employees) for people without a corporate e-mail. Each gets a code at their personal e-mail, creates a password and joins with the Só mensagens profile.

To add many at once, use **Importar planilha** (import a spreadsheet) and paste up to 500 lines of name, employee number and e-mail:

```text
Maria da Silva; 20431; maria@example.com
João Pereira; 20432; joao@example.com
```

The name needs a surname, and the employee number has 4 to 6 digits. Columns can be separated by semicolons, commas or tabs. Lines with a mistake are pointed out, and the correct ones are added anyway.

| Action | Effect |
| --- | --- |
| Reenviar código (resend code) | Sends a new code and cancels the previous one |
| Bloquear acesso (block access) | Ends their access at once and cancels pending codes. They stay on the list |
| Desbloquear (unblock) | Gives access back. Someone who never got in needs a new code |

### Organize into groups

A group is a team, shift or site. It has:

- a **handle**, to mention everyone at once, such as `@motoristas-cwb`;
- an **access profile**, added to each person's own;
- **automatic channels**: whoever joins the group joins them.

Whoever leaves the group leaves its channels, except those another group of theirs also uses. Deleting a group takes nobody out of the channels.

On the group's page, select people to move them to another group or to send the same direct message to each one.

### Remove someone

Removing ends the person's sessions and takes them out of the groups. Their messages stay. To come back, they need a new invite **by e-mail**: the link and earlier invites don't work.

### Channels

- Whoever created a channel, or an administrator, can archive it. Only administrators restore it.
- An archived channel can still be read, but takes no messages.

## Superadmin

A superadmin's account is separate: it can't be in a workspace, so use a different e-mail from the one you chat with. Every login to it asks for a confirmation.

### Workspaces

In **Workspaces** you create a workspace with its name and the e-mail of whoever will run it; that person gets an invite. There you also invite other administrators, cancel invites, export the list and suspend workspaces.

**Suspender** (suspend) keeps everyone out without deleting anything. **Reativar** (reactivate) lets them back in.

### Platform

In **Geral** (general):

| Setting | Default | Range |
| --- | --- | --- |
| Platform name and logo | Pauta | Logo in PNG or JPG, up to 2 MB |
| Idioma (language) | Portuguese | Portuguese, English or Spanish, for whoever [hasn't picked another](user-guide.md#language) |
| Só por convite (invite only) | off | When on, only people with an invite sign up |
| Size per file | 25 MB | 1 to 100 MB |
| Space per workspace | no limit | from 1 GB |
| Invites valid for | 7 days | 1 to 30 days |
| Codes valid for | 7 days | 1 to 30 days |

The limits apply to every workspace, from the next uploads, invites and codes on.

### E-mail

Pauta depends on e-mail for logins, invites and codes. When you save a server in **E-mail**, Pauta sends you a test message and only keeps the server if it goes out. The server has to take STARTTLS, usually on port 587; port 465 doesn't work.

If the mail server stops and nobody can log in, follow [Nobody receives e-mails](self-hosting.md#nobody-receives-e-mails) on the server. A **login key** or an authenticator app on your account avoids being locked out.

### History

**Histórico** (history) records administrative actions, such as administrators invited, profiles changed, people blocked, workspaces suspended and settings changed. You filter by person, workspace, action and date, and export it as a spreadsheet. Messages don't show up there.
