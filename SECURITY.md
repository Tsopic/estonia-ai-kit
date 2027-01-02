## Tallinn Secure Software Practices for OSS

_A security baseline from the OWASP Tallinn Chapter_

This project follows the **Tallinn Secure Software Practices for OSS**, developed to help open source maintainers and contributors build and maintain secure software. It provides a baseline of practical security practices informed by OWASP.

---

## Reporting Security Issues

Report vulnerabilities in the Tehtu fork privately to [security@tehtu.com](mailto:security@tehtu.com). Include the affected version, what happened and a minimal example using invented data. Keep credentials, private URLs and financial records out of the report. Do not post security details in a public issue.

See [Tehtu’s security contact page](https://tehtu.com/security) for disclosure guidance.

---

## Secure Development Practices

### Secrets and Credentials

- Never commit secrets (API keys, passwords, tokens) to the codebase.
- Keep credentials in a local secret manager. Keep this public fork free of Actions, environment and Dependabot secrets.
- Enable secret scanning and use pre-commit hooks to prevent accidental leaks.

### Dependencies and Supply Chain

- Pin dependencies and avoid using unmaintained packages.
- Use automated tools (e.g., Dependabot, OSV Scanner) to identify known vulnerabilities.
- Review and verify new dependencies before adding them.
- Consider generating an SBOM (Software Bill of Materials) for major releases.

### Code and Commit Hygiene

- All changes must go through pull requests with at least one code review.
- Protect the main branch (e.g., require PRs, reviews, passing CI).
- Encourage signed commits and signed release tags.
- Avoid force-pushes and direct commits to protected branches.

### CI in the Tehtu fork

Pull requests run on disposable GitHub-hosted runners with no token permissions. The workflows fetch the exact public commit anonymously and run tests without passing the Actions environment. CI checks both Go CLIs and tests TypeScript when affected.

A newly created stable version tag starts [release verification](./CONTRIBUTING.md#github-releases). A separate job checks the tag against the tip of `main` and rebuilds on a clean runner. Only that job requests `contents: write`. The built-in GitHub token is passed only to the final step, which checks the revision again and verifies the draft downloads before publication. No registry tokens, deployment keys or user credentials are needed. Compare the release checksums with the files you download and check that the tag belongs to this repository.

Keep repository Actions settings restricted to local actions, require full commit SHAs, set default workflow permissions to read, disable PR approval by Actions and require approval for every outside contributor. Review changes to workflows and dependency manifests before approving runs. Default permissions alone do not prevent a changed workflow from requesting more access.

This fork belongs to a personal account. If moving it to an organization, exclude it from organization secret and runner access before enabling Actions. Do not grant cloud roles to this repository through OIDC.

### CI/CD and Build Security

- Run builds in isolated, ephemeral environments.
- Use least-privilege CI tokens and restrict access to secrets.
- Review third-party CI/CD actions and pin versions or SHAs.
- Do not deploy unreviewed code to production environments.

---

## Vulnerability Handling Process

Once a vulnerability is confirmed:

1. It is triaged and, if valid, addressed privately.
2. A patch is prepared and tested.
3. A security advisory is published (with CVE if applicable).
4. A new version is released with the fix.
5. Acknowledgment is given to the reporter if appropriate.

---

## Contributor Expectations

All contributors are expected to:

- Follow secure coding practices (e.g., input validation, output encoding).
- Not introduce known vulnerable dependencies or unsafe constructs.
- Respect code review and CI checks before merging.
- Enable 2FA on GitHub or any platform with elevated access.
- **Sign and author your Git commits** using a verified identity.

### Commit Signing and Authorship

We require contributors to use **verified identities** in Git commits. Whenever possible, commits should be **GPG-signed** or **signed via GitHub’s verified web UI**.

This helps ensure:

- **Authenticity** – each change can be traced to a real, accountable contributor.
- **Integrity** – signed commits cannot be modified without detection.
- **Trust** – the project’s code history remains verifiable and auditable.

Unsigned or anonymous commits may be flagged and rejected in pull requests, especially for contributors with elevated privileges. See [GitHub’s documentation on signing commits](https://docs.github.com/en/authentication/managing-commit-signature-verification/about-commit-signature-verification) to get started.

---

## References and Resources

- [OWASP Secure Coding Practices](https://owasp.org/www-project-secure-coding-practices/)
- [OWASP Top Ten](https://owasp.org/www-project-top-ten/)
- [OpenSSF Best Practices](https://openssf.org/best-practices/)
- [GitHub Security Features](https://docs.github.com/en/code-security)
- [OWASP Dependency-Check](https://owasp.org/www-project-dependency-check/)
- [disclose.io Safe Harbor Terms](https://disclose.io/)

---

**Security baseline by the OWASP Tallinn Chapter.**
For updates or suggestions, visit: [https://owasp.org/www-chapter-tallinn](https://owasp.org/www-chapter-tallinn)
