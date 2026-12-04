# Fluemail

An open source desktop e-mail client. Fluemail brings Gmail, Outlook, Yahoo and any IMAP/POP3 account into one unified inbox, keeps working offline, and lets AI assistants work with your mail through the [Model Context Protocol (MCP)](https://modelcontextprotocol.io), with you in control.

> [!NOTE]
> **Status: planning.** Nothing is ready to use yet. Follow the [issues](https://github.com/sawtooth-works/fluemail/issues) to see what is being built.

## First release

- Connect Gmail and Outlook with OAuth 2.0, Yahoo with an app password, and any other provider through IMAP/POP3 and SMTP, with automatic server discovery
- Unified inbox, plus the folders of each account
- Safe reading: sanitized HTML, remote images blocked by default
- Compose, reply, reply all and forward, with a signature for each account
- Archive, delete, move, read/unread, tags and undo
- Search the local copy of your mail
- Offline-first: a local cache and an outbox
- A read-only MCP server, off by default, for any MCP client

The full scope is in [#1](https://github.com/sawtooth-works/fluemail/issues/1).

## Stack

Go and [Wails v3](https://v3.wails.io), with a React + TypeScript interface in the operating system's webview, and SQLite for local storage. Fluemail targets Windows, macOS and Linux.

The decisions behind it: [stack and platforms (#2)](https://github.com/sawtooth-works/fluemail/issues/2), [how accounts connect to providers (#3)](https://github.com/sawtooth-works/fluemail/issues/3) and [OAuth registration (#4)](https://github.com/sawtooth-works/fluemail/issues/4).

## Development

The desktop app lives in [`apps/desktop`](apps/desktop). Its README explains how to set up, run, build and lint it.

## Contributing

Issues and pull requests are welcome. Before starting a task from an epic, comment on it so work is not duplicated. A contributing guide is on its way ([#13](https://github.com/sawtooth-works/fluemail/issues/13)).

Questions and ideas: join the Sawtooth Works community on [Discord](https://discord.gg/W6sKEvXvtv).

## License

[MIT](LICENSE)
