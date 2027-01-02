# Changelog

What changes for the people who use Pauta and for those who run a server. The server and the apps share one version.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.5.0] - 2027-01-02

### Added

- The history tells who became an administrator through a group, who stopped being one, and which password links were sent.

### Changed

- New messages reach everyone's screen without waiting behind the e-mails. Whoever runs the processes without the `compose.yml` sets `BROADCAST_QUEUE` and the new options of `queue:work`: see [Processes](docs/configuration.md#processes).
- Workspaces with many messages open faster, and so do the pages of groups. Updating the server creates two indexes on the messages.
- A new message, a reaction, a pin or a draft reloads only what it changes, instead of the whole page.
- Conversations with many people and messages respond faster, also while someone is typing.
- **Membros**, **Funcionários**, the people without a group, **Itens salvos** and the pinned messages come in pages of 20, and the search looks at everyone. The filters of **Membros** and **Funcionários** stay in the address.

### Fixed

- Each thread keeps its own text: switching threads carried the text over to the other one.
- "Também enviar para" in a thread no longer deletes the channel's draft.
- A message or an edit the server refuses says why and keeps its text. A message that can't go out can be discarded.
- Messages sent in a row arrive in the order they were written.
- The mark of new messages no longer shows in the wrong conversation, and the bar of pinned messages counts the old ones too.
- Escape closes one thing at a time, and Ctrl+S and Ctrl+R on a message no longer save it or open its thread.
- Some buttons and labels were always in Portuguese.
- A tab in the background no longer marks messages as read, so their mentions keep the badge and go in the digest.
- Desktop notifications follow the preferences in every workspace, respect the muted conversations and no longer announce a direct conversation that was only opened.
- The sidebar catches up by itself when the connection comes back.
- The names of everyone in the workspace no longer reach the browser of people whose profile doesn't allow the directory.
- **Membros** always shows an invite link that works. It kept showing the old one after it expired.
- An employee who is blocked, or who hasn't used the access code yet, no longer gets stuck when their profile changes: the change is refused until they can enter.
- A permission that came with an update is saved in the workspaces that already existed.
- **Threads** starts with the ones that got the latest replies, so an old thread with a new reply no longer falls off the list.
- Inviting several people sends every invite or none.

## [0.4.1] - 2026-12-28

### Changed

- Searching messages for a common word is faster. Updating the server prepares every message for it: with many messages, the update can take a while and the chat stops responding until it ends, so pick a quiet time. The database also takes more disk space from then on; check the free space first.

### Fixed

- The bar of pinned messages follows the person's language, instead of always saying "fixadas".
- Excluding a word from the search, as in `entrega -atrasou`, also leaves out the messages with its variations, such as "atrasaram", in the three languages.

## [0.4.0] - 2026-12-27

### Added

- Recovery codes: turning on the authenticator app gives 8 codes, and each one logs in once if the phone is lost. Whoever already uses the app keeps it, and creates the codes in **Preferências > Segurança**.

### Changed

- Updating the server logs everybody out, once. On the same browser, the password is enough to come back, except for those who confirm every login.
- Turning the authenticator app on or off logs out the account's other devices.
- Access codes now have 10 characters after `AT-`. Updating the server cancels the codes nobody used yet: send those people a new one in **Funcionários**.
- The language picked on the login page is only for who isn't logged in. After the login, Pauta uses the one in **Preferências**, or else the platform's.

### Fixed

- Many addresses guessing access codes at once no longer block everybody's codes.
- On a shared computer, a person no longer sees the language somebody else picked.
- Search finds the variations of a word in English and Spanish too, not only in Portuguese.
- Form errors say what is wrong in Portuguese and Spanish, instead of "Confira este campo".

## [0.3.0] - 2026-12-26

### Added

- Pauta in Portuguese, English and Spanish: the pages, the messages, the e-mails, the exports and the apps. The superadmin picks the platform's language in **Geral**, and each person can pick another one in **Preferências**, only for themselves. Until somebody changes it, everything stays in Portuguese.
- `@channel` works like `@canal`.

### Changed

- Access codes now have 8 characters after `AT-`. Updating the server cancels the codes nobody used yet: send those people a new one in **Funcionários**.
- Invite codes now have 10 characters after the prefix. Updating the server replaces each workspace's invite link, and the old link stops working: copy the new one in **Membros**. Invites already sent by e-mail still work.
- A channel opens faster when it has long threads. The replies load when you open the thread, 50 at a time.
- A channel's details list its 50 most recent files.

### Fixed

- Guessing access codes is now limited for the whole server, not only for each address.
- A file can no longer be replaced after its message is sent.

## [0.2.0] - 2026-12-25

The first version of the desktop and phone apps.

### Added

- Apps for Windows, macOS, Linux and Android. Type your company's server address once, and the app opens there every time.
- Files open and download inside the app. On Android you can also share them with other apps.
- On Linux, files dragged from the file manager attach to the conversation.
- When the server can't be reached, the app says so and offers to try again.

## [0.1.1] - 2026-12-24

The first version to install on your own server.

### Added

- Workspaces with channels, direct messages, threads, reactions, mentions, search and files.
- Administration of people, groups and access profiles, with an audit log.
- Login with e-mail, Google or an access code, and a second step by e-mail, authenticator app or generated key.
- `./pauta` installs, updates, backs up and restores a server.

[0.5.0]: https://github.com/gabrzb/pauta/releases/tag/v0.5.0
[0.4.1]: https://github.com/gabrzb/pauta/releases/tag/v0.4.1
[0.4.0]: https://github.com/gabrzb/pauta/releases/tag/v0.4.0
[0.3.0]: https://github.com/gabrzb/pauta/releases/tag/v0.3.0
[0.2.0]: https://github.com/gabrzb/pauta/releases/tag/v0.2.0
