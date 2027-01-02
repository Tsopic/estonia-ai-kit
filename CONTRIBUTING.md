# Contributing to Estonia AI Kit

[Tehtu](https://tehtu.com) maintains this fork under [AGPLv3](./LICENSE). Sign off every commit. For external contributions the maintainer also checks the existing contributor agreement manually. Contact [legal@tehtu.com](mailto:legal@tehtu.com) about the process before contributing if you have questions.

## 1. Developer Certificate of Origin (DCO)

Every commit must carry a `Signed-off-by` line. This is your statement that you
wrote the code (or otherwise have the right to submit it) under the project
license. See [developercertificate.org](https://developercertificate.org).

Add it automatically with the `-s` flag:

```bash
git commit -s -m "feat: add my change"
```

This appends a trailer like:

```
Signed-off-by: Your Name <your.email@example.com>
```

Forgot to sign off? Fix it before pushing:

```bash
git commit --amend -s            # the latest commit
git rebase --signoff origin/main # the whole branch
git push --force-with-lease
```

The **CI** workflow checks every commit in your PR for this trailer.

## 2. Contributor License Agreement (CLA)

The [original CLA](./CLA.md) names Stefano Amorelli as the recipient of its grants, including relicensing rights. The repository transfer does not change the agreement. Contributors retain copyright. See [the fork’s notices](./NOTICE.md).

The automated CLA bot runs upstream only. If you have already signed upstream, identify the relevant public record in your pull request. For a first contribution, contact [legal@tehtu.com](mailto:legal@tehtu.com) for manual verification. Do not post private agreements or personal details in a public comment.

## Pull request checklist

- [ ] Commits are signed off (`git commit -s`)
- [ ] Existing CLA verified manually for external contributions
- [ ] Tests and linters pass locally (`npx nx affected --target=test,lint`)
- [ ] The PR description explains **why** the change is needed

## GitHub Releases

Update the root version in `package.json` and `package-lock.json` in a reviewed pull request. The public fork keeps its local-actions-only policy. Pull requests can test the archives without release permissions.

After CI passes on the merged commit, tag the current `main` revision from a clean checkout. Use a new stable version for every release.

```sh
git fetch origin main
test "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" || exit 1
tag="v$(node -p "require('./package.json').version")"
git tag -a "$tag" -m "Estonia AI Kit $tag"
git push origin "refs/tags/$tag"
```

The tag starts the release workflow. It runs the tests, builds the six platform ZIPs, runs both Linux binaries with `--help` and compares the build with an independent rebuild on a fresh runner. The final step uses the short-lived GitHub token to create a draft, downloads and compares every file, then publishes. The tag must still point to the tip of `main`. No npm credentials or portal access are needed.

For a local check, run `python3 -IB .github/release/test_build.py` and `python3 -IB .github/release/build.py --tag "$tag" --out "$PWD/../kit-downloads"` from the clean commit. Use the same Go version recorded in `SOURCE.txt` to reproduce a download.

The workflow refuses to replace a release or resume an existing draft. Inspect failed drafts before taking action. Ship fixes under a new version. Never move a published tag.
