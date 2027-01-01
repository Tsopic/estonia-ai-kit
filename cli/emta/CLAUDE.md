# emta

CLI for Estonian Tax and Customs Board (EMTA) e-services. Binary at `./emta` (or build with `go build -o emta .`).

## Using the CLI

### Login (interactive, requires user to scan QR code)

Read the [e-MTA skill](../../plugins/emta/skills/emta/SKILL.md) before using a live session. In T3 Code, use the [private QR handoff](../../plugins/emta/skills/emta/references/t3.md) when the user requests it. For a local desktop use the following command.

```sh
./emta login --qr-window
```

Session is stored in the OS keychain (encrypted). Expires after ~30 minutes.

### Switch represented companies

Use `./emta company list --json` privately, then `./emta company use --company 12345678` with the verified registry code. Keep the explicit company on subsequent commands. Finish one company’s filing and receipt checks before switching.

### Logout

```sh
./emta logout
```

### List TSD declarations

```sh
./emta tsd list              # current year
./emta tsd list --year 2025  # specific year
```

### Show TSD declaration summary (tax codes 110-119)

```sh
./emta tsd show <declaration-id>
```

Use `--company` with the verified registry code for each online read. Get the declaration ID from `tsd list`. Verify company, period and status before using that ID with `tsd annex7` or `tsd inf1`. Both accept `--file PATH` instead of an ID for local CSV or HTML tables. Use `prepayment --file PATH` for local statements. File mode is offline and cannot be combined with `--company`, `--account` or `--pdf`. Check missing or unsupported data in the portal.

### Read balances, claims and prepayment statements

Reuse the intended company's saved Smart-ID session and verify its registry code with `--company` on every online read.

```sh
./emta balance --company 12345678 --as-of 2026-10-31
./emta balance --company 12345678 --as-of 2026-10-31 --basis mta --json
./emta claims --company 12345678 --json
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31 --account E --json
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31 --account E --pdf statement.pdf
```

Replace the example registry code. `balance` reads dated e-MTA Saldopäringud, including prepayment balances by account type and claims with their total. Its default `--basis accrual` includes separate interest. `--basis mta` uses the e-MTA closure view without separate interest. Neither is a signed certificate. `claims` reads today's official dashboard totals for due and future claims and interest, not a historical snapshot.

Online `prepayment` reads an inclusive date range for account type `E` by default. Choose `R` or another account code shown by `balance` with `--account`. Choose either `--json` or `--pdf NEWPATH`. The PDF comes from the portal and an existing local file is never overwritten. These commands do not change portal data.

### Annual INF 14 part III

Follow the [INF 14 workflow](../../plugins/emta/skills/emta/SKILL.md#file-annual-inf-14-part-iii). Only `inf14 submit` files the reviewed draft. Obtain explicit filing authorization. Use `inf14 status` for reconciliation.

### Prepare a TSD correction

Follow the [draft procedure](../../plugins/emta/skills/emta/SKILL.md#prepare-a-dividend-correction) for a single DK dividend that was never paid. Start with a preview. Every draft operation requires explicit authorization. Never sign or file.

## Notes

- The rotating Smart-ID QR opens locally. Use `./emta login` for terminal display. Keep the QR and viewer URL private.
- If you get "session expired", the user needs to run `login` again
- Do not hardcode company/person names
