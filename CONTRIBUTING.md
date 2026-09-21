# Contributing and Reporting Errata

Thank you for helping improve the companion material for *Let Us Go Further!*

## Report a Problem

Open a GitHub issue at
<https://github.com/rahulsidpatil/let-us-go-further-code/issues> and include:

- the book edition, chapter, and page or section;
- the companion path and commit or release tag;
- the command you ran and the exact observed result;
- the relevant Go and tool versions; and
- a minimal reproduction that contains no credentials or private data.

Use GitHub's private vulnerability-reporting channel for a suspected security
issue. Do not publish exploit details or secrets in a public issue.

## Propose a Correction

Keep pull requests narrow. Explain which book statement or exercise the change
supports, add or update tests where behavior changes, and run:

```bash
make validate
```

The examples are intentionally small teaching fixtures. A change that turns a
fixture into a general framework or vendor-specific integration may be declined
even when it is technically valid.

By submitting a contribution, you agree that it may be distributed under this
repository's license.
