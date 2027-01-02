<div align="center">

# 🏰 Estonia AI Kit 🇪🇪

Maintained by [Tehtu](https://tehtu.com) · [Tehtu documentation](https://docs.tehtu.com/) · [Upstream project by Stefano Amorelli](https://github.com/stefanoamorelli/estonia-ai-kit)

![Estonia AI Kit](https://github.com/user-attachments/assets/3ba87546-da28-4b27-b3b8-05eba2d2c5a4)

<sup><a href="https://unsplash.com/photos/snow-covered-brown-white-and-gray-concrete-castle-under-cloudy-skies-2OSEWkQHiGI">Photo by Ilya Orehov on Unsplash, modified with AI</a></sup>

![](https://badge.mcpx.dev?type=server&features=resources,tools 'MCP server with features')
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.0-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Go](https://img.shields.io/badge/Go-1.25.6+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Claude Desktop](https://img.shields.io/badge/Claude_Desktop-Ready-5E45CE?logo=anthropic&logoColor=white)](https://claude.ai)
[![VS Code](https://img.shields.io/badge/VS_Code-Compatible-0098FF?logo=visualstudiocode&logoColor=white)](https://code.visualstudio.com/)
[![Nx](https://img.shields.io/badge/Nx-Monorepo-143055?logo=nx&logoColor=white)](https://nx.dev)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

</div>

> [!NOTE]
> This is a community-driven open source project and is not affiliated with, endorsed by, or connected to the Estonian government or any official Estonian institutions.

## Using Estonia AI Kit with Tehtu

Start in [Tehtu](https://tehtu.app) or [connect your agent to Tehtu MCP](https://docs.tehtu.com/CLAUDE_GUIDE). If a check needs information that Tehtu cannot retrieve, use this fork to verify it against e-MTA or the e-Business Register. The kit runs separately and needs its own setup and permissions.

| What you need to check | Where to start |
| --- | --- |
| Tax balances on a specific date, claims, prepayments or submitted TSDs | [e-MTA CLI](./cli/emta/README.md) · [Eestikeelne juhend](./cli/emta/README.et.md) |
| A simple KMD main form or an initial equity contribution on TSD Annex 7 | Compare the local XML with an [e-MTA export](./cli/emta/README.md#compare-local-returns-with-e-mta-exports). Check KMD INF separately. |
| Annual INF 14 Part III for health expenses only | [Check the XML and existing return](./cli/emta/README.md#file-annual-inf-14-part-iii) before importing. Ask for approval before import and again before filing. Verify the receipt. |
| Annual report status or a supported micro-entity report | [RIK CLI and MCP](./mcp/rik/ANNUAL.md) check the public record and compare draft figures. Sign and submit in the registry portal. |

Verify the company’s registry code and reporting period first. Stop if the company, status or figures are unclear. Keep Smart-ID codes, login links and tax files private. A matching export alone does not prove filing. The e-MTA CLI cannot submit KMD or TSD.

## 📖 What is Estonia AI Kit?

Estonia AI Kit provides **MCP servers**, **command-line tools** and **agent skills** for working with Estonian public data, government services and banking.

### 🎯 What is MCP?

Model Context Protocol (MCP) is an open protocol that standardizes how AI applications connect with external data sources and tools. Estonia AI Kit implements MCP servers for various Estonian services, making them accessible to AI models like Claude, GPT, and others.

## 📦 What's Included

This toolkit covers **government services** (tax, business registry, legal data, statistics) and **private sector services** (banking). Some require personal authentication via Smart-ID/ID-card.

### 🏛️ Government Services

| Package                                                   | Description                                   | Type        | Auth     | Status       |
| --------------------------------------------------------- | --------------------------------------------- | ----------- | -------- | ------------ |
| [`@estonia-ai-kit/rik-mcp-server`](./mcp/rik)             | Estonian Business Register (RIK)              | MCP Server  | None     | 🔶 WIP       |
| [`@estonia-ai-kit/open-data-mcp-server`](./mcp/open-data) | Statistics Estonia / Open Data Portal         | MCP Server  | None     | 🔶 WIP       |
| [`cli/emta`](./cli/emta)                                  | e-MTA tax records and annual INF 14 Part III | CLI / Skill | Smart-ID | Experimental |
| [`rag/riigiteataja`](./rag/riigiteataja)                  | Estonian Legal Document RAG pipeline          | RAG         | None     | 🔶 WIP       |
| [`@estonia-ai-kit/shared`](./packages/shared)             | Shared utilities and types                    | Library     | -        | ✅ Ready     |

### 🏦 Private Sector Services

| Package                | Description                                 | Type        | Auth     | Status     |
| ---------------------- | ------------------------------------------- | ----------- | -------- | ---------- |
| [`cli/lhv`](./cli/lhv) | LHV Bank - accounts, transactions, payments | CLI / Skill | Smart-ID | ✅ Working |

> [!IMPORTANT]
> **CLI tools that require authentication** (Smart-ID, ID-card) authenticate as _you_ and access _your_ data. Sessions expire after ~30 minutes.

## 🚀 Quick Start

### CLI Tools / Skills

```bash
# Install the EMTA CLI from this fork with Go 1.25.5 or later
git clone https://github.com/tehtu/estonia-ai-kit.git
(cd estonia-ai-kit/cli/emta && go install .)

# Optional LHV CLI (Go 1.25.6 or later)
(cd estonia-ai-kit/cli/lhv && go install .)
```

**EMTA** (Tax & Customs):

```bash
emta login --qr-window         # Rotating Smart-ID QR in the local browser
emta tsd list                  # List your TSD declarations
emta tsd show 123456           # Replace 123456 with the ID from the list
emta logout                    # Remove the local session
```

**LHV Bank**:

```bash
lhv auth --interactive             # Authenticate via Smart-ID
lhv get-accounts                   # List accounts
lhv get-transactions               # View transactions
lhv pay --help                     # SEPA payment options
```

### MCP Servers

```bash
# Install dependencies
bun install

# Build all packages
bun run build
```

Add to your Claude Desktop configuration (`~/Library/Application Support/Claude/claude_desktop_config.json` on macOS):

```json
{
  "mcpServers": {
    "estonia-rik": {
      "command": "node",
      "args": ["/path/to/estonia-ai-kit/mcp/rik/dist/index.js"]
    },
    "estonia-open-data": {
      "command": "node",
      "args": ["/path/to/estonia-ai-kit/mcp/open-data/dist/index.js"]
    }
  }
}
```

### Claude Code Plugins

This repository includes a [Claude Code plugin marketplace](https://docs.anthropic.com/en/docs/claude-code/plugins) with ready-to-use skills for AI-assisted workflows.

```bash
# Add the marketplace (one-time setup)
/plugin marketplace add tehtu/estonia-ai-kit

# Install a plugin (e.g., LHV Bank or EMTA)
/plugin install lhv@estonia-ai-kit
/plugin install emta@estonia-ai-kit
/plugin install rik@estonia-ai-kit
```

Each plugin bundles a skill file that teaches Claude Code how to use the corresponding CLI tool. Install each CLI separately. For annual reports, follow the [RIK build and setup instructions](./mcp/rik/ANNUAL.md).

## 🛠️ Project Structure

```
estonia-ai-kit/
├── cli/                       # CLI tools / skills (authenticated services)
│   ├── emta/                  # EMTA Tax & Customs CLI (Go)
│   └── lhv/                   # LHV Bank CLI (Go)
├── mcp/                       # MCP servers
│   ├── rik/                   # Business Register
│   └── open-data/             # Statistics Estonia
├── plugins/                   # Claude Code plugin marketplace
│   ├── emta/                  # EMTA plugin + skill
│   ├── lhv/                   # LHV plugin + skill
│   └── rik/                   # Annual report plugin + skill
├── packages/                  # Shared TypeScript libraries
│   ├── shared/                # Common utilities
│   └── riigiteataja-api-client/
├── rag/                       # RAG pipelines
│   └── riigiteataja/          # Legal documents
└── tests/                     # E2E tests
```

## ⚡ Technical Stack

| Component              | Technology                            | Purpose                             |
| ---------------------- | ------------------------------------- | ----------------------------------- |
| **MCP Servers**        | TypeScript, @modelcontextprotocol/sdk | AI assistant integration            |
| **CLI Tools / Skills** | Go, Cobra                             | Terminal access and AI agent skills |
| **API Clients**        | Axios, native fetch, net/http         | HTTP/REST communication             |
| **Data Processing**    | CSV parsing, HTML parsing, JSON       | Handle various data formats         |
| **Monorepo**           | Nx workspace                          | Consistent tooling and code sharing |

## 🧑‍💻 Development

### Prerequisites

- [Node.js 22.12+](https://nodejs.org/) and [Bun 1.0+](https://bun.sh/) for MCP servers and TS packages
- [Go 1.25.6+](https://go.dev/) for CLI tools

### Setup

```bash
git clone https://github.com/tehtu/estonia-ai-kit.git
cd estonia-ai-kit

# TypeScript packages
bun install
bun run build

# Go CLI tools
(cd cli/emta && go build -o emta .)
(cd cli/lhv && make install)
```

### Testing

```bash
# TypeScript packages
bun run test
npx nx test rik-mcp-server
npx nx test open-data-mcp-server
npx nx test shared
```

## 🔗 Estonian Government Resources

- 🏛️ [e-Business Register](https://ariregister.rik.ee/eng) - Official business registry portal
- 💼 [EMTA (Tax & Customs)](https://www.emta.ee/en) - Estonian Tax and Customs Board
- 📊 [Open Data Portal](https://andmed.eesti.ee/) - Estonian government open data
- 🔐 [X-Road](https://x-tee.ee/en/) - Estonian data exchange platform
- 🇪🇪 [e-Estonia](https://e-estonia.com/) - Digital society overview
- 📚 [RIK Developer Portal](https://avaandmed.ariregister.rik.ee/en) - Business registry API documentation

## 🤝 Contributing

PRs and issues welcome.

Fork → Branch → Commit → Push → PR

## ⚖️ License

This open-source project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**. This means:

- ✅ You can use, modify, and distribute this software
- ✅ If you modify and distribute it, you must release your changes under AGPL-3.0
- ✅ If you run a modified version on a server, you must provide the source code to users
- 📄 See the [LICENSE](./LICENSE) file for full details

For commercial licensing options or other licensing inquiries, please contact **stefano@amorelli.tech**.

---

<div align="center">
  <p>
    <strong>Copyright © 2025 Stefano Amorelli</strong><br>
    Released under the GNU Affero General Public License v3.0<br>
    <a href="https://amorelli.tech">amorelli.tech</a> • <a href="mailto:stefano@amorelli.tech">stefano@amorelli.tech</a><br>
    <br>
    Made with ❤️ in Tallinn for Estonia's digital future 🇪🇪<br>
    Enjoy! 🎉
  </p>
</div>
