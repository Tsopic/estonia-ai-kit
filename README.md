<p align="center">
  <a href="https://tehtu.com"><img src=".github/assets/tehtu.png" alt="Tehtu" width="80" height="80"></a>
</p>

# Estonia AI Kit

MCP servers, command-line tools and agent skills for Estonian tax records, the Business Register, public data and banking. Maintained by [Tehtu](https://tehtu.com), based on [Stefano Amorelli’s upstream project](https://github.com/stefanoamorelli/estonia-ai-kit).

## Use with Tehtu

Start in [Tehtu](https://tehtu.app) or [connect your agent to Tehtu MCP](https://docs.tehtu.com/CLAUDE_GUIDE). When a check needs information Tehtu cannot retrieve, use this kit to verify it against e-MTA or the e-Business Register. The kit runs separately and needs its own setup and permissions.

- [Tehtu setup and Estonia AI Kit guide](https://docs.tehtu.com/CLAUDE_GUIDE#estonia-ai-kit)
- [Tehtu agent plugins](https://github.com/tehtu/plugins)
- [Standalone setup](#standalone-setup)

| Task | Guide |
| --- | --- |
| Check tax balances on a specific date, claims, prepayments or submitted TSDs | [e-MTA guide](./cli/emta/README.md) · [Eestikeelne juhend](./cli/emta/README.et.md) |
| Compare a simple KMD main form or an initial equity contribution on TSD Annex 7 | [Compare local XML with an e-MTA export](./cli/emta/README.md#compare-local-returns-with-e-mta-exports). Check KMD INF separately. |
| Prepare annual INF 14 Part III for health expenses only | [Check the XML and existing return](./cli/emta/README.md#file-annual-inf-14-part-iii) |
| Check annual report status or prepare a supported micro-entity report | [RIK guide](./mcp/rik/README.md#verify-an-annual-report-prepared-in-tehtu) · [Eestikeelne juhend](./mcp/rik/ANNUAL.md) |

Confirm the company’s registry code and reporting period before each check. Stop if the company, status or figures are unclear.

### Approvals and safety

Authentication, importing, signing and filing are separate actions. Ask for approval before an INF 14 import and again before filing. Verify the exported draft against the original XML and check the filing receipt. For annual reports, check existing drafts and pending submissions first, compare both years with independently read portal figures, then have a board member review and sign in the registry portal. Submit separately and retain the accepted report and receipt.

Keep Smart-ID codes, login links, credentials and tax files private. Authenticated tools act as you and can access your data. A matching export alone does not prove filing. The e-MTA CLI cannot submit KMD or TSD. Check the [service guides](#use-with-tehtu) for supported forms and limits.

## Standalone setup

You can use the kit without Tehtu. Install only the tools you need. These are separate connections to the relevant services, with their own authentication and permissions.

### Download the e-MTA and LHV tools

[GitHub Releases](https://github.com/tehtu/estonia-ai-kit/releases/latest) provides a ZIP for Linux, macOS (`darwin`) and Windows. Choose `amd64` for Intel or AMD and `arm64` for Apple silicon or another 64-bit ARM processor. Each ZIP contains both tools. Install only the ones you need.

Download the ZIP and `SHA256SUMS` from the same release. Compare the full checksum for your file before extracting it. For example, on Linux run `sha256sum estonia-ai-kit-v1.2.0-linux-amd64.zip`. On macOS use `shasum -a 256` and on Windows use `Get-FileHash -Algorithm SHA256` with your own filename. Stop if the values differ.

Extract to a directory you control. Run `./emta --help` or `./lhv --help` there (use `.exe` on Windows). The downloads include licence notices and a link to the exact source commit. The MCP servers and skills are in the source archive. Installation does not sign you in.

### Clone the repository

```sh
git clone https://github.com/tehtu/estonia-ai-kit.git
cd estonia-ai-kit
```

Run the following commands from this repository root unless a guide says otherwise.

### e-MTA and LHV command-line tools

Use Go 1.25.5 or later for e-MTA, or Go 1.25.6 or later for both tools. Ensure your Go binary installation directory is on `PATH`.

```sh
(cd cli/emta && go install .)

# Optional banking CLI
(cd cli/lhv && go install .)
```

Replace the sample registry code and year with the company and period you intend to check. Verify the selected company before reading its records.

```sh
CODE=12345678
emta login --qr-window --company "$CODE"
emta tsd list --year 2026 --company "$CODE"
emta logout
```

See the [e-MTA guide](./cli/emta/README.md), [Estonian e-MTA guide](./cli/emta/README.et.md) and [LHV guide](./cli/lhv/README.md) for company selection, authentication and available commands.

### RIK annual report CLI and MCP

Use Node.js 22.12 or later. The following commands skip dependency install scripts and build the RIK package only.

```sh
npm ci --ignore-scripts --no-audit --no-fund
npm run build --workspace mcp/rik

# Offline example with fictional data, no sign-in or submission
node mcp/rik/dist/annual/cli.js annual prepare --file mcp/rik/examples/micro.json
```

The example prepares supported micro-report figures locally. It does not establish eligibility or file a report. See the [English RIK guide](./mcp/rik/README.md#verify-an-annual-report-prepared-in-tehtu) and [Estonian annual report guide](./mcp/rik/ANNUAL.md) before using real company data.

To expose the annual report tools to an MCP client, add this server configuration. Replace the absolute path with your checkout location.

```json
{
  "mcpServers": {
    "estonia-rik": {
      "command": "node",
      "args": ["/absolute/path/to/estonia-ai-kit/mcp/rik/dist/index.js", "--annual-only"]
    }
  }
}
```

`--annual-only` avoids the SQLite database and bulk data download. Public filing-status lookups need network access but no sign-in. Report preparation uses local inputs. An MCP client also receives the data you send it.

Full company and board-member search needs additional setup with the native SQLite dependency, downloaded registry data and an imported database. Follow the [RIK search setup](./mcp/rik/README.md#step-1-build-the-database-for-local-company-searches), then run the server without `--annual-only`. The annual-only installation above does not prepare full search.

### Claude Code skills

Add this kit’s marketplace and install the skills you need.

```text
/plugin marketplace add tehtu/estonia-ai-kit
/plugin install emta@estonia-ai-kit
/plugin install rik@estonia-ai-kit
/plugin install lhv@estonia-ai-kit
```

Skills provide agent instructions. Install the corresponding CLI separately. For Tehtu’s own connection and workflows, use [Tehtu plugins](https://github.com/tehtu/plugins) and the [Tehtu agent guide](https://docs.tehtu.com/CLAUDE_GUIDE).

## Other packages

| Package | Purpose |
| --- | --- |
| [Open Data MCP](./mcp/open-data/README.md) | Statistics Estonia and public datasets |
| [Riigi Teataja RAG](./rag/riigiteataja/README.md) | Legal document retrieval |
| [Shared utilities](./packages/shared/README.md) | Common TypeScript types and helpers |
| [RIK MCP](./mcp/rik/README.md) | Registry search and annual report tools |
| [LHV CLI](./cli/lhv/README.md) | Accounts, transactions and banking operations |

See each package’s guide for its setup and current limitations. Public source portals include the [e-Business Register](https://ariregister.rik.ee/eng), [Tax and Customs Board](https://www.emta.ee/en) and [RIK open data portal](https://avaandmed.ariregister.rik.ee/en).

## Contributing and support

Read the [contribution guide](./CONTRIBUTING.md) before opening a pull request. Send security reports privately using the [security policy](./SECURITY.md). For installation and usage, contact [support@tehtu.app](mailto:support@tehtu.app). Keep private company data and credentials out of issues.

This community project is not affiliated with or endorsed by the Estonian government or any official Estonian institution or bank.

## License and attribution

This fork remains under the [GNU Affero General Public License v3.0](./LICENSE). See [licensing, source and attribution](./NOTICE.md) for changes in this fork, component notices and obligations for modified versions.

Copyright © 2025 [Stefano Amorelli](https://amorelli.tech). Subsequent contributions remain with their respective authors.

[Tehtu](https://tehtu.com) (OÜ HMB tech) maintains this fork. Contact [legal@tehtu.com](mailto:legal@tehtu.com) about licensing. Tehtu’s hosted accounting product is separate from this AGPL-licensed kit.
