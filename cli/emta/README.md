# EMTA CLI

[Eestikeelne juhend TSD ja dividendide kontrollimiseks](./README.et.md)

CLI for Estonian Tax and Customs Board (EMTA) e-services. Authenticates via Smart-ID QR code and provides access to TSD (Income and Social Tax Return) declarations.

> [!IMPORTANT]
> **Unofficial, open source & experimental.** This is a community-driven project, part of [Estonia AI Kit](https://github.com/stefanoamorelli/estonia-ai-kit). It is not affiliated with, endorsed by, or connected to the Estonian Tax and Customs Board (EMTA) or any Estonian government institution. It relies on undocumented web interfaces (HTML parsing, internal redirect chains) that **can break at any time** without notice. Sessions expire after ~30 minutes. Use at your own risk. The authors accept no liability for any issues arising from its use.

> [!WARNING]
> **Security considerations for agentic use.** If you use this CLI as a skill for an AI agent (e.g., via shell access), be aware that you are granting the agent access to an authenticated government session containing sensitive tax data. Always review agent actions before approving them, and understand the risks of prompt injection and tool misuse in agentic workflows. Read more about agentic AI security:
>
> - [OWASP Top 10 for LLM & Generative AI](https://owasp.org/www-project-top-10-for-large-language-model-applications/)
> - [OWASP Agentic AI Threats and Mitigations](https://genai.owasp.org/resource/agentic-ai-threats-and-mitigations/)
> - [MCP Security: Tool Poisoning Attacks (Invariant Labs)](https://invariantlabs.ai/blog/mcp-security-notification-tool-poisoning-attacks)

## About this fork

[Tsopic/estonia-ai-kit](https://github.com/Tsopic/estonia-ai-kit) includes [upstream main at 241878c](https://github.com/stefanoamorelli/estonia-ai-kit/commit/241878cd3a6e15e685dce5c8d8f156e16bbc19ed) and [PR #17 through 560f0ac](https://github.com/stefanoamorelli/estonia-ai-kit/pull/17). It reads the current GovSSO login form, sends the requested language header and selects the represented person in WFM before opening TSD. Installing upstream with `@latest` may omit these fixes. This fork excludes the KMD changes in [PR #11](https://github.com/stefanoamorelli/estonia-ai-kit/pull/11).

The CLI lists declarations and reads TSD summaries. It has no commands to change or file returns, read annex 7 or INF 1, or inspect the prepayment account. Selecting the represented person changes the portal session.

## Prerequisites

- [Go 1.25.5+](https://go.dev/dl/)
- Smart-ID account and permission to view the intended taxpayer’s TSD declarations
- An available OS keychain, such as an unlocked GNOME Keyring on Linux

## Build this fork

```sh
git clone https://github.com/Tsopic/estonia-ai-kit.git
cd estonia-ai-kit/cli/emta
go build -trimpath -o emta .
./emta --help
```

Run the examples from this directory. For a command on your PATH, run `go install .` here and add the Go binary directory to your PATH.

## Usage

### Login

Authenticate via Smart-ID QR code. If several principals are available, select the company or person by name and registration code. A single principal is selected automatically. Stop on any principal or TSD setup warning, even if login reports success.

```sh
./emta login
```

Session is stored in the OS keychain (macOS Keychain, GNOME Keyring, Windows Credential Manager) and expires after ~30 minutes server-side.

To remove the local session from the keychain, run the following command. This does not revoke the server session.

```sh
./emta logout
```

### List TSD Declarations

```sh
./emta tsd list              # current year
./emta tsd list --year 2025  # specific year
```

### Show TSD Summary

```sh
./emta tsd show 123456
```

Replace `123456` with the ID of the current submitted version from `tsd list`. Verify the represented person, period and status in the output. If any of them is missing or unexpected, check the portal before using the data. HTML changes can produce an empty list or omit amounts. A missing row does not establish a zero balance.

## Check the build without signing in

```sh
go mod verify
go test -trimpath -count=1 ./...
go vet ./...
./emta tsd list --help
./emta tsd show --help
```

These checks use local fixtures and help text. Live Smart-ID authentication and comparison with a filed return require an authorized user.

## How It Works

1. **Authentication**: Smart-ID QR code login via the EMTA login page, which hands over to GovSSO and TARA (Estonia's national authentication services), following the full OIDC redirect chain back to `maasikas.emta.ee`.

2. **Session persistence**: Access token and HTTP cookies are stored in the OS keychain (encrypted by default). This avoids writing sensitive credentials to plain text files on disk. Subsequent commands retrieve the session from the keychain without re-authenticating.

3. **TSD data**: The TSD application is server-rendered HTML. Data is extracted by parsing the HTML response since no JSON API is available.

4. **Principal selection**: When accessing TSD, the EMTA portal requires selecting a represented person/company via the WFM (Workflow Manager) subsystem.

## License

AGPL-3.0. See [LICENSE](./LICENSE).

Copyright (c) 2025 Stefano Amorelli
