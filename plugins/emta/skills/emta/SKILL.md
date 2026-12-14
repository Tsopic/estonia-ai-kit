# EMTA CLI Skill

Interact with the Estonian Tax and Customs Board (EMTA) through the `emta` tool. Authenticate via Smart-ID QR code, list and view TSD (Income and Social Tax Return) declarations.

## Pre-flight: Check Authentication

The EMTA CLI uses Smart-ID QR code authentication. Sessions expire after ~30 minutes.

If a command fails with "session expired" or similar, the user needs to re-authenticate:

```bash
emta login --qr-window
```

Login is interactive. Use the rotating QR in the local browser or run `emta login` in a private terminal. Never paste the QR, viewer URL or session in chat. Tell the user to scan it with their Smart-ID app. If several principals are available, the user selects a company or person. A single principal is selected automatically.

To remove the saved local session:

```bash
emta logout
```

## Commands

### List TSD declarations

```bash
emta tsd list              # current year
emta tsd list --year 2025  # specific year
```

### Show a TSD summary

```bash
emta tsd show <declaration-id>
```

Use the ID of the applicable submitted version from `tsd list`. Verify the represented person, period and status. Stop on setup warnings or missing or conflicting identity details.

### Review dividend payments and prepayment statements

After verifying the summary, use `emta tsd annex7 <declaration-id>` and `emta tsd inf1 <declaration-id>`. Each requires a unique supported view link. Alternatively supply `--file PATH` in place of the ID. Run `emta prepayment --file PATH` on a local UTF-8 CSV or HTML statement. All three commands support `--json`. Keep output private, including recipient names and statement details.

Verify each table against e-MTA. Treat missing data as unknown. Do not infer a zero amount or a missing filing from incomplete HTML output.

## Important

- Login is always interactive (Smart-ID QR code). Ask the user to scan when running `login`.
- If you get "session expired", the user needs to run `login` again.
- Sessions expire after ~30 minutes server-side.
- Do not hardcode company or person names.
