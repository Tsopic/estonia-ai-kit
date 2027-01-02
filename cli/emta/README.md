# EMTA CLI

[Eestikeelne juhend TSD, saldode ja ettemaksukonto kontrollimiseks](./README.et.md)

CLI for Estonian Tax and Customs Board (EMTA) e-services. Authenticates via Smart-ID QR code and reads TSD declarations, dated balances, current claims and prepayment statements.

> [!IMPORTANT]
> **Unofficial, open source & experimental.** This is a community-driven project, part of [Estonia AI Kit](https://github.com/tehtu/estonia-ai-kit). It is not affiliated with, endorsed by, or connected to the Estonian Tax and Customs Board (EMTA) or any Estonian government institution. It relies on undocumented web interfaces (HTML parsing, internal redirect chains) that **can break at any time** without notice. Sessions expire after ~30 minutes. Use at your own risk. The authors accept no liability for any issues arising from its use.

> [!WARNING]
> **Security considerations for agentic use.** If you use this CLI as a skill for an AI agent (e.g., via shell access), be aware that you are granting the agent access to an authenticated government session containing sensitive tax data. Always review agent actions before approving them, and understand the risks of prompt injection and tool misuse in agentic workflows. Read more about agentic AI security:
>
> - [OWASP Top 10 for LLM & Generative AI](https://owasp.org/www-project-top-10-for-large-language-model-applications/)
> - [OWASP Agentic AI Threats and Mitigations](https://genai.owasp.org/resource/agentic-ai-threats-and-mitigations/)
> - [MCP Security: Tool Poisoning Attacks (Invariant Labs)](https://invariantlabs.ai/blog/mcp-security-notification-tool-poisoning-attacks)

## Check Tehtu records against e-MTA

Start with [Tehtu MCP](https://docs.tehtu.com/CLAUDE_GUIDE#estonia-ai-kit), then check the Tehtu app or authorised Tehtu CLI. Use this separate tool when e-MTA must supply the missing evidence. You can also check the official portal yourself. A Tehtu connection grants no e-MTA access.

1. Match the company’s registry code and the payment or tax period in both systems. Keep `--company` on financial reads. If the company changes, verify the new selection in e-MTA too. Stop if access is denied or the identity is unclear.
2. For year-end, use [dated balances](#dated-balances-and-current-claims) and [prepayment movements](#online-prepayment-statements). Current claims cannot establish the balance on a past date. Before a payment, verify the exact tax, period and available credit.
3. For a manually uploaded KMD or TSD, [compare supported exports](#compare-local-returns-with-e-mta-exports). Check the submitted version and confirmation in e-MTA separately. This CLI cannot file KMD or TSD.
4. For [annual INF 14 Part III](#file-annual-inf-14-part-iii), Tehtu’s `get_inf14_status` checks export requirements. The kit’s `emta inf14 status` checks the portal against your XML. Permission to review covers neither import nor submission. Verify each separately and check the receipt before reporting success.

Never switch tools to retry an uncertain write. Keep private exports, Smart-ID codes, QR images and login links out of chat and logs.

## About this fork

[tehtu/estonia-ai-kit](https://github.com/tehtu/estonia-ai-kit) includes [upstream main at 241878c](https://github.com/stefanoamorelli/estonia-ai-kit/commit/241878cd3a6e15e685dce5c8d8f156e16bbc19ed) and [PR #17 through 560f0ac](https://github.com/stefanoamorelli/estonia-ai-kit/pull/17). It reads the current GovSSO login form, sends the requested language header and selects the represented person in WFM before opening TSD. Installing upstream with `@latest` may omit these fixes. This fork excludes the KMD changes in [PR #11](https://github.com/stefanoamorelli/estonia-ai-kit/pull/11).

The CLI lists declarations, reads TSD summaries and supports selected annex tables, dated balances, current claims and online or local prepayment statements. It can also prepare an unsubmitted correction for one dividend that was never paid. The only supported filing is annual INF 14 part III. TSD corrections remain drafts. Selecting the represented person changes the portal session.

## Prerequisites

- [Go 1.25.5+](https://go.dev/dl/)
- Smart-ID account and permission to view the intended taxpayer’s TSD declarations
- An available OS keychain, such as an unlocked GNOME Keyring on Linux

## Build this fork

```sh
git clone https://github.com/tehtu/estonia-ai-kit.git
cd estonia-ai-kit/cli/emta
go build -trimpath -o emta .
./emta --help
```

Run the examples from this directory. For a command on your PATH, run `go install .` here and add the Go binary directory to your PATH.

## Usage

### Login

Authenticate via Smart-ID QR code. If several principals are available, select the company or person by name and registration code. A single principal is selected automatically. Check the selected name and code and wait for confirmation that the session was saved.

```sh
./emta login --qr-window
./emta login --qr-window --company 12345678  # use your registry code
./emta login                                # terminal QR
```

Choose one command. Run the window option on the computer where you can see the default browser. A temporary viewer on `127.0.0.1` displays rotating QR images generated locally. Scan with Smart-ID and verify the service on your phone. The image disappears after authentication. Check the terminal for the result. Keep the viewer URL and QR private. Reloading the tab loses its key. If the browser fails to open, cancel and use terminal mode.

Session is stored in the OS keychain (macOS Keychain, GNOME Keyring, Windows Credential Manager) and expires after ~30 minutes server-side.

### Switch companies without another Smart-ID login

```sh
./emta company list --json
./emta company use --company 12345678
./emta inf14 status --company 12345678 --year 2026 --file annual.xml
```

Replace the example code and file with the intended company's details. The list includes represented Estonian companies only. Keep it private. The switch resolves a unique company from the current mandates and checks its registry code, legal type, country and internal identifier in the portal before updating the OS keychain. Use `--json` on either company command for structured output. An expired session still requires Smart-ID.

One company is active at a time. Keep passing `--company` on financial commands to check the selected company. If a switch fails, the portal may have changed even though the saved selection stayed the same. Run `company use` again and verify the result before continuing. Never change companies in another tab or device during a filing. Local online commands share a session lock. If a crash leaves a **directory** named `emta-cli/session.lock` under the user cache, confirm that no CLI process is active before removing the empty directory. Leave a regular lock file in place. The separate INF 14 write lock still applies.

### Logout

To remove the local session from the keychain, run the following command. This does not revoke the server session.

```sh
./emta logout
```

### Smart-ID in T3 Code

Ask the agent to display the rotating QR in the T3 browser panel. Follow the [private T3 handoff](../../plugins/emta/skills/emta/references/t3.md). Unix integration clients can pass `--qr-fd N` with an inherited writable pipe descriptor of at least 3. Read one newline-terminated loopback URL and immediately open it in a trusted local browser. Keep the process running through confirmation. The viewer closes when authentication ends. Never log the URL or put it in a message.

### File annual INF 14 part III

Use only for an Estonian company whose sole INF 14 data for the year are eligible health expenses. Verify the source records, whole euros (22200), distinct employee count (22210), company, year and absence of other sections. The UTF-8 XML must have root `inf14` and only `regKood`, `aasta`, `c22200_kulud_kokku` and `c22210_tootajate_arv`. Keep the original file for every step. The portal displays the annual return in Q4.

```sh
set -- --company "$REGISTRY" --year "$YEAR" --file "$XML"
emta inf14 check "$@"
emta inf14 status "$@"
```

`check` is offline. For online operations select the exact company in a valid Smart-ID session. The CLI uses the English e-MTA portal over HTTP. With authorization to create a draft, run `emta inf14 import "$@"` only after `No records`. This uploads the file and checks the resulting export. Import refuses an existing record for the year. Keep other operators and devices from editing the same period throughout the workflow. The portal can replace drafts on upload.

Only with explicit authorization to file, verify `In preparation`, compare the expense total and employee count and use the returned `id` as `DRAFT_ID`. **This next command files the return.**

```sh
emta inf14 submit "$@" --draft-id "$DRAFT_ID"
```

Only `Confirmed` with a matching XML export proves filing. Retain the registration number privately. When uncertain run `status` with the original file before taking further action. Never retry a write blindly. The local lock serializes CLI writes for one OS user. If a process crashes, verify that it has stopped and reconcile the portal state before removing the empty `emta-cli/inf14.lock` directory under the user's cache. Corrections, quarterly reports, other sections and multiple records are unsupported.

### List TSD Declarations

```sh
./emta tsd list              # current year
./emta tsd list --year 2025 --company 12345678  # use your registry code
```

### Show TSD Summary

```sh
./emta tsd show 123456
```

Company logins retain the selected Estonian registry code in the keychain. Use `--company 12345678` on any online TSD read to verify the represented party explicitly, including on older sessions. Change that example to the expected registry code. A mismatch stops the read. An annex must match its summary on represented party, period, status and currency. File mode cannot verify the represented party.

Replace `123456` with the ID of the current submitted version from `tsd list`. Verify the represented person, period and status in the output. If any of them is missing or unexpected, check the portal before using the data. HTML changes can produce an empty list or omit amounts. A missing row does not establish a zero balance.

### Dated balances and current claims

Reuse a saved Smart-ID session for the intended company. Replace `12345678` with its registry code. These commands verify the represented company and only read portal data.

```sh
./emta balance --company 12345678 --as-of 2026-12-31
./emta balance --company 12345678 --as-of 2026-12-31 --basis mta --json
./emta claims --company 12345678 --json
```

`balance` reads e-MTA Saldopäringud for the requested date. It includes prepayment balances by account type, claims and their total. The default `--basis accrual` includes interest separately. `--basis mta` uses the e-MTA closure view and does not include that separate interest figure. The query does not issue a signed certificate.

For year-end reconciliation use the last day of the financial year. Accrual includes subsequent corrections to earlier periods. The MTA view assigns changes made after monthly close to the first open period. Repeat the accrual query if earlier declarations change before the annual report is approved.

`claims` reads today's official dashboard totals, including due and future claims and interest. It is not a historical snapshot. Do not use it to establish the claims balance on the date passed to `balance`.

### Online prepayment statements

```sh
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31 --account R --json
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31 --account E --pdf statement.pdf
```

The online statement reads the selected account type for the inclusive date range. The default `E` selects the prepayment account. Use `--account R` for the state fee and security account, or select another code listed by `balance`. `--json` returns structured data. `--pdf NEWPATH` saves the portal's PDF to a new local file and refuses to overwrite an existing file. Choose either `--json` or `--pdf`. These commands do not change portal data.

### Annex 7, INF 1 and prepayment transactions

```sh
./emta tsd annex7 123456
./emta tsd inf1 123456
./emta tsd annex7 --file annex7.html
./emta tsd inf1 --file inf1.csv --json
./emta prepayment --file statement.csv --from 2026-07-01 --to 2026-10-31
```

Check the summary first. Online annex commands follow a unique supported view link on that declaration only. If unavailable, use a local UTF-8 CSV or HTML table (32 MiB maximum). Prepayment also accepts a local file. File mode works offline and cannot be combined with `--company`, `--account` or `--pdf`. All three commands support `--json`. These layouts are experimental and tested with fixtures. Verify the company, period and results against the original.

- Annex 7 supports scalar code and amount rows with an optional description before or after the code.
- INF 1 accepts headers such as `13000;13020;13050;13060`. Identifier columns are masked. Names and payment amounts remain sensitive.
- Prepayment accepts headers such as `Date;Amount;Type;Description`. Dates are inclusive. The output retains source columns. A transaction with insufficient evidence of inflow or settlement is marked `unknown`.

### Prepare a dividend correction in e-MTA

Use the Estonian portal for a payment month from 2025 onward. This workflow supports one domestic individual with a single taxable DK dividend on INF 1. Confirm that the entire reported amount was never paid in cash or in kind, including by offset. Check the original return, bank records and any other settlement first. A later payment belongs in its actual month.

Replace the sample values. Run the preview alone and review the reported tax and total before requesting a copy. Creating the copy writes to e-MTA with reason VET, “Väljamakset tegelikult ei toimunud”.

```sh
set -- tsd prepare-dividend-correction 123456 --company 12345678 --period 2026-02 --amount 1234.56
./emta "$@"
./emta "$@" --create-draft --confirm-no-payout
```

Replace `234567` with the returned `draft_id`. Inspect the unmodified copy first. The update clears annex 7 code 7008, removes the matching INF 1 row and runs the portal check. If e-MTA rejects the remaining empty INF 1, the command removes that empty form and checks again.

```sh
./emta "$@" --draft-id 234567
./emta "$@" --draft-id 234567 --update-draft --confirm-no-payout
```

These requests are separate. On failure check the existing draft in e-MTA before retrying. To repeat validation on an updated copy use `--check-draft` instead of `--update-draft`. Both run a portal action. A result of `draft_verified_not_submitted` means the checked copy remains open. Review the other annexes in e-MTA before filing separately. The original remains in force until the correction takes effect.

## Check the build without signing in

```sh
go mod verify
go test -trimpath -count=1 ./...
go vet ./...
./emta tsd list --help
./emta tsd show --help
./emta balance --help
./emta claims --help
./emta prepayment --help
```

These checks use local fixtures and help text. Install Node.js to include the QR viewer DOM test. Live Smart-ID authentication and comparison with a filed return require an authorized user.

## How It Works

1. **Authentication**: Smart-ID QR code login via the EMTA login page, which hands over to GovSSO and TARA (Estonia's national authentication services), following the full OIDC redirect chain back to `maasikas.emta.ee`.

2. **Session persistence**: Access token and HTTP cookies are stored in the OS keychain (encrypted by default). This avoids writing sensitive credentials to plain text files on disk. Subsequent commands retrieve the session from the keychain without re-authenticating.

3. **TSD data**: The TSD application is server-rendered HTML. Data is extracted by parsing the HTML response since no JSON API is available.

4. **Principal selection**: When accessing TSD, the EMTA portal requires selecting a represented person/company via the WFM (Workflow Manager) subsystem.

5. **Account data**. The settlements service uses a separate session token and verifies the represented company. The dashboard check also requires the portal principal to match. The commands reject incomplete lists and missing monetary fields. When a statement is too large, request shorter date ranges. Keep PDF and JSON exports private.

## Compare local returns with e-MTA exports

Keep both files private. The following commands run offline and print the matched fields as JSON. Confirm the submission status separately in e-MTA.

```sh
./emta kmd compare --company 12345678 --period 2026-11 --file input.xml --export main-form.zip
./emta tsd compare-contribution --company 12345678 --period 2026-03 --file contribution.xml --export tsd.xml
```

For KMD6, download the main form in English as a ZIP or CSV. The comparison covers 24% transactions, input VAT, optional EU goods and the resulting tax or overpayment. Check the VAT INF annexes separately. For TSD, export XML from the summary. Only a single initial equity contribution on annex 7 is supported, with zero tax and no previous balance. A mismatch or unsupported layout exits with an error.

## License

AGPL-3.0. See [LICENSE](./LICENSE).

Copyright (c) 2025 Stefano Amorelli

[Tehtu](https://tehtu.com) maintains this fork. See [license notices and contacts](../../NOTICE.md).
