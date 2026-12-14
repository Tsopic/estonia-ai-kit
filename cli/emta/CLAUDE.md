# emta

CLI for Estonian Tax and Customs Board (EMTA) e-services. Binary at `./emta` (or build with `go build -o emta .`).

## Using the CLI

### Login (interactive, requires user to scan QR code)

Read the [e-MTA skill](../../plugins/emta/skills/emta/SKILL.md) before using a live session. In T3 Code, use the [private QR handoff](../../plugins/emta/skills/emta/references/t3.md) when the user requests it. For a local desktop use the following command.

```sh
./emta login --qr-window
```

Session is stored in the OS keychain (encrypted). Expires after ~30 minutes.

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

Use `--company` with the verified registry code for each online read. Get the declaration ID from `tsd list`. Verify company, period and status before using that ID with `tsd annex7` or `tsd inf1`. Both accept `--file PATH` instead of an ID for local CSV or HTML tables. Use `prepayment --file PATH` for local statements. Check missing or unsupported data in the portal.

### Prepare a correction

Follow the [draft procedure](../../plugins/emta/skills/emta/SKILL.md#prepare-a-dividend-correction) for a single DK dividend that was never paid. Start with a preview. Every draft operation requires explicit authorization. Never sign or file.

## Notes

- The rotating Smart-ID QR opens locally. Use `./emta login` for terminal display. Keep the QR and viewer URL private.
- If you get "session expired", the user needs to run `login` again
- Do not hardcode company/person names
