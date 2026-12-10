# Contributing

Thanks for your interest in the Bird Go SDK.

This repository is a **read-only release mirror**. The SDK is generated and maintained upstream, and each release is published here as a snapshot. Commits are not authored directly on this mirror.

## Issues

Issues are welcome here: bug reports, missing functionality, and questions all help. Include the SDK version (the release tag), your Go version, and a minimal reproduction where possible.

## Pull requests

Pull requests are welcome and reviewed here. Because this mirror is generated, an accepted change is **ported upstream** and ships in the next release rather than being merged on the mirror directly. When that happens, your commit is carried over with a `Co-authored-by` trailer so you keep authorship credit.

A few things to know before you open a PR:

- **Changes to generated files (`internal/oapi/` and `*.gen.go`) cannot be accepted.** That code is regenerated from Bird's public OpenAPI specification and surface catalog on every release, so edits there are overwritten. If something is wrong in generated output, open an issue describing the API behavior instead; the fix belongs in the spec or generator config.
- Hand-written facade files (`bird.go`, `email.go`, `webhooks.go`, and other non-`*.gen.go` files in package `bird`) are the place for idiomatic improvements, bug fixes, and documentation.

## License

By contributing you agree that your contributions are licensed under the [MIT License](./LICENSE).
