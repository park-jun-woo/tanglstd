# tanglstd

[![version](https://img.shields.io/badge/version-0.1.7-blue)](https://github.com/park-jun-woo/tanglstd/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow)](https://opensource.org/licenses/MIT)

[한국어](README.ko.md)

The TANGL standard function packages. Rule and do functions called from TANGL business documents, plus their Go APIs, built on the [toulmin](https://github.com/park-jun-woo/toulmin) engine. The engine core (the `toulmin` package) stays in the toulmin repository.

- Module: `github.com/park-jun-woo/tanglstd`
- Packages live directly under the repository root, e.g. `github.com/park-jun-woo/tanglstd/response`
- Moved from toulmin `go/pkg/` (commit `10d098f`).

## Function Contract

Every rule and do function in the packages below follows this contract. New functions do too.

| Kind | Signature | What it does |
|---|---|---|
| rule | `func(ctx toulmin.Context, specs toulmin.Specs) (float64, any)` | Judges only. Reads the context, never writes it. The verdict is in [-1, 1] (positive = holds); the second value is the evidence |
| do | `func(ctx toulmin.Context, specs toulmin.Specs) error` | Executes. Writes only its declared outputs to the context. Failure is an `error` (`errors.ServiceError` when it carries HTTP meaning) |

- **Input**: required via `toulmin.Arg[T](ctx, specs, "name")` (missing, absent path, unresolved `CtxRef` or nil is an error), optional via `toulmin.OptArg[T]` (missing or nil is the zero value). A required input for which nil is a meaningful value (comparison operands such as `expression.Equals`, `IsEmpty`) is read with `Specs.Get`. Values arrive as `InSpec{Name, Value}`; context references (`InSpec{Path}`, or `toulmin.CtxRef{Path}` anywhere inside a value) are resolved at read time.
- **Output**: `specs.Set(ctx, "name", v)`. The actual context path is decided by the caller's `OutSpec{Name, Path}`.
- **No hard-coded context keys.** All inputs and outputs go through specs. The only exception is the `response` package writing to `"response"` (`response.CtxKey`).
- **Registration**: one `var Funcs = toulmin.Registry{"F": {Fn: F, Usage: …}}` per package (R1, R3). Every exported rule and do must be in `Funcs`, and only what is in `Funcs` is callable from TANGL (R2, checked by `Registry.Check`).
- **Usage**: YAML `in:`/`out:` mapping names to Go types. Names are lower-case kebab-case (`password-hash`). A single `"*": any` (`toulmin.WildcardName`) under `in:` accepts any input name.
- **No value-returning `(any, error)` functions.** Results are emitted as do outputs. Rules are `(float64, any)`; the old `(bool, any)` form is deprecated and removed in the next cleanup.
- **When the target is missing** (expired included), a do follows the one rule below. Whether something exists is judged by a rule, not by a do.

| Kind | do | Target missing |
|---|---|---|
| Delete | `file.Delete`, `storage.DeleteFile`, `session.Delete`, `cache.Delete` | Success (idempotent) |
| Resource lookup | `file.Download`, `session.Get` | 404 `*errors.ServiceError` (code `not_found`). No output is written |
| Cache lookup | `cache.Get` | Not an error. No output is written, so a miss differs from an empty value. A later step reading that value with `Arg` fails; to branch on a miss, the document judges it with `expression.IsEmpty` |

## Judgment Packages

Frameworks providing domain-specific rule functions and Spec types on top of the toulmin core.

| Package | Domain | Key API | Spec Types |
|---|---|---|---|
| `policy` | Access control (auth, authorization, IP, rate limit) | `Guard` (net/http middleware) | `RoleSpec`, `OwnerSpec`, `IPListSpec`, `HeaderSpec` |
| `state` | State transitions (FSM) | `Machine.Can`, `Mermaid()` | `OwnerSpec`, `ExpirySpec` |
| `approve` | Multi-step approval | `Flow.Evaluate` | `ApproverSpec`, `ThresholdSpec` |
| `price` | Discount judgment (coupons, membership) | `Pricer.Evaluate` | `DiscountSpec`, `MemberSpec`, `BulkOrderSpec` |
| `feature` | Feature flags (rollout, toggle) | `Flags.IsEnabled` | `AttributeSpec`, `PercentageSpec`, `RegionSpec` |
| `moderate` | Content moderation (hate speech, spam) | `Moderator.Review` | `ClassifierSpec`, `TrustScoreSpec`, `MinPostsSpec` |

## Runtime Packages (ported from ssac `pkg/`)

The ssac runtime ported to the rule/do form. Only functions in each package's `var Funcs toulmin.Registry` are callable from TANGL (R2). Arguments and outputs are passed as `toulmin.InSpec`/`OutSpec`; functions read with `toulmin.Arg`, `OptArg`, `Specs.Get` and write with `Specs.Set`. Usage (YAML `in:`/`out:`, kebab-case name → Go type) lives in each `funcs.go`. A single `"*": any` under `in:` is a wildcard — it accepts any input name, so tangl does not check argument names for that function (`response.JSON`).

| Package | rule | do | Go API |
|---|---|---|---|
| `auth` | `VerifyPassword` | `HashPassword`, `GenerateResetToken`, `NewOpaqueToken`, `IssueToken`, `RefreshToken`, `CreateRefresh`, `VerifyToken`, `Logout`, `RefreshRotate` | `Configure`, `Init`, `RefreshStore`, `NewMemoryRefreshStore`, cookie helpers |
| `authz` | `Check` | — | `Init`, `Ownerships`, `OwnershipMapping` |
| `cache` | — | `Set`, `Get`, `Delete` | `Init`, `CacheModel`, `NewMemoryCache` |
| `session` | — | `Set`, `Get`, `Delete` | `Init`, `SessionModel`, `NewMemorySession` |
| `client` | — | `Describe` | — |
| `config` | — | — | `Get`, `MustGet` |
| `crypto` | `VerifyOTP` | `Encrypt`, `Decrypt`, `GenerateOTP`, `HashToken` | — |
| `expression` | `IsEmpty`, `IsNotEmpty`, `Equals`, `NotEquals`, `EqualsIgnoreCase`, `NotEqualsIgnoreCase`, `IsIn`, `IsNotIn`, `IsGreaterThan`, `IsNotGreaterThan`, `IsLessThan`, `IsNotLessThan`, `IsAtLeast`, `IsNotAtLeast`, `IsAtMost`, `IsNotAtMost`, `IsTrue`, `IsNotTrue` | — | — |
| `errors` | — | `Response` | `ServiceError`, `New`, `Wrap`, `WithDetails` |
| `file` | — | `Upload`, `Download`, `Delete` | `Init`, `FileModel`, `NewLocalFile`, `NewS3File` |
| `google` | — | `FetchTokeninfo`, `ValidateClaims` | `Init` |
| `image` | — | `Thumbnail`, `OgImage` | — |
| `mail` | — | `SendEmail`, `SendTemplateEmail`, `SendAccountMail`, `SendSecurityNotice` | — |
| `mfa` | — | `NewTotpSecret`, `CheckTotp`, `GenerateBackupCodes`, `HashBackupCode` | — |
| `pagination` | — | — | `Page[T]`, `Cursor[T]` |
| `pgtypex` | — | — | `ToPg*`, `FromPg*`, `IsNilPg*`, `UUIDToString` |
| `queue` | — | `Publish` | `Init`, `SetBackend`, `Subscribe`, `Start`, `Close`, `PublishTx`, `WithTx` |
| `response` | — | `JSON`, `JSONStatus`, `NoContent`, `Redirect`, `File`, `Cookie`, `ClearCookie`, `Header` | `Value`, `FileData`, `Kind`, `From` |
| `redact` | — | — | `ReplaceAttr`, `DefaultKeys` |
| `storage` | — | `UploadFile`, `DeleteFile`, `PresignURL` | — |
| `text` | — | `GenerateSlug`, `SanitizeHTML`, `TruncateText` | — |

Each package's `README.md` has the details.

## toulmin Dependency and Release Procedure

During development, the `replace` in `go.mod` points at a local toulmin checkout.

```
require github.com/park-jun-woo/toulmin/go v0.10.0
replace github.com/park-jun-woo/toulmin/go => /home/parkjunwoo/6-github/toulmin/go
```

At release time, clean it up in this order.

1. Push the toulmin core changes tanglstd relies on and tag the Go submodule `go/vX.Y.Z` (the module lives under `go/`, so the tag needs the `go/` prefix).
2. In tanglstd `go.mod`, delete the `replace` line and set `require github.com/park-jun-woo/toulmin/go` to that tagged version.
3. Run `go mod tidy`, then make `go build ./...`, `go vet ./...`, `go test ./...` pass.
4. Tag tanglstd `vX.Y.Z`. Bump the version badge in README.md and README.ko.md together.

## License

MIT. See [LICENSE](LICENSE); third-party dependencies are listed in [NOTICE](NOTICE).
