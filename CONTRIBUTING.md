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
