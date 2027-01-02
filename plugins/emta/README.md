# EMTA Plugin for Claude Code

Claude Code plugin for interacting with the Estonian Tax and Customs Board (EMTA). Authenticate via Smart-ID QR code, list and view TSD (Income and Social Tax Return) declarations and prepare a [dividend correction draft](../../cli/emta/README.md#prepare-a-dividend-correction-in-e-mta) with explicit approval. The CLI cannot submit KMD or TSD. Its only supported filing is [annual INF 14 Part III for health expenses only](../../cli/emta/README.md#file-annual-inf-14-part-iii). Import and submission require separate approvals.

When working with Tehtu, [check Tehtu first](../../cli/emta/README.md#check-tehtu-records-against-e-mta). Use the kit for separately authorised reads of missing e-MTA evidence. Never retry a send through the kit.

> [!IMPORTANT]
> This plugin is experimental and not affiliated with the Estonian Tax and Customs Board (EMTA) or any Estonian government institution. It requires the emta binary to be built and available on your PATH.

## Prerequisites

Follow the [CLI setup instructions](../../cli/emta/README.md) to build the fork. Run `go install .` from `cli/emta` and check that `emta --help` works on your PATH.

## Install

```
/plugin marketplace add tehtu/estonia-ai-kit
/plugin install emta@estonia-ai-kit
```

## T3 Code and Codex

Install the [emta skill](skills/emta/SKILL.md) by copying the full `skills/emta` directory, including `references`, into your personal skills directory. Start a new session to discover the skill. For a remote desktop, request the QR in T3 Code and verify the service on your phone.

## Security

This plugin accesses real tax data through an authenticated government session. Review agent actions before approving them.

Further reading: [OWASP Top 10 for LLM Applications](https://genai.owasp.org/resource/owasp-top-10-for-llm-applications-2025/) | [OWASP Top 10 for Agentic Applications](https://genai.owasp.org/resource/owasp-top-10-for-agentic-applications-for-2026/)

## License

AGPL-3.0. See [LICENSE](../../LICENSE).

Copyright (c) 2025 [Stefano Amorelli](https://amorelli.tech)

[Tehtu](https://tehtu.com) maintains this fork. See [license notices and contacts](../../NOTICE.md).
