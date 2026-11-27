---
name: goframe-go-style
description: "Implement GoFrame services with gf-generated API controllers, DAOs, and services, following project conventions and idiomatic Go."
---

# GoFrame Go Style

Use this skill when implementing or changing a GoFrame application, especially when the change touches an API controller, DAO, service interface, service implementation, request/response DTO, or database model.

## Project Structure Boundary

- Follow the repository's existing directory structure exactly. Do not create new project directories for convenience, new layers, alternate package layouts, or one-off helpers.
- Under `internal/worker`, put scheduled jobs in `task` and RabbitMQ message listeners in `queue`.
- The allowed directory expansions are:
  - adding a business-module subdirectory under `internal/service/logic` when the new business domain genuinely needs its own implementation package and the existing logic layout supports that pattern;
  - adding a provider or integration subdirectory under `internal/sdk` when introducing a genuinely new SDK type or provider and following the existing SDK layout.
- Before adding a file, locate the corresponding existing directory and follow its package, naming, and generation pattern. If no suitable existing directory exists outside `internal/service/logic` or `internal/sdk`, stop and report the structural conflict rather than inventing a new directory.
- The directory restriction applies to API modules, version directories, controllers, services, DTOs, DAOs, utilities, tests, and configuration-related code; only the `internal/service/logic` and `internal/sdk` exceptions above are allowed.

## Non-negotiable Generation Rules

- API controllers, DAOs, and service interfaces/implementations must be created or updated through the GoFrame CLI (`gf gen ...`). Do not hand-create files that the generator owns.
- Before generating, inspect the repository's `go.mod`, `config`, `hack`/generator configuration, existing generated files, and templates. Reuse the repository's configured paths, package names, naming rules, and custom templates.
- Confirm the CLI and its syntax first:

  ```bash
  gf version
  gf gen -h
  gf gen ctrl -h
  gf gen dao -h
  gf gen service -h
  ```

- Use the repository's actual generation commands and flags. Do not assume defaults when the project has custom templates or output directories.
- After schema, API, or service-contract changes, regenerate the affected artifacts and review the diff. Do not edit generated `internal` files or files marked as generated unless the project's generator template explicitly owns the customization.
- If `gf` is unavailable or generation cannot run, stop before fabricating generated files. Report the missing prerequisite and the exact command that must be run.

## Layer Responsibilities

### API

- In this repository, the existing `api` tree is the canonical standard. Preserve its structure and conventions instead of introducing a parallel layout:

  ```text
  api/<module>/<module>.go
  api/<module>/v1/<operation>.go
  ```

  For example, `api/business/business.go` contains the generated service-facing API interface, while `api/business/v1/package_list.go` contains the versioned request/response definitions.
- Keep module interfaces in `api/<module>/<module>.go`; keep versioned API definitions in `api/<module>/v1` (or the matching existing version directory).
- Follow the current repository's use of `g.Meta` route metadata, `g.Meta` tags, and embedded authentication payloads such as `*jwt.Payload` where applicable.
- API definition files must use the layout `/api/<module>/<version>/<definition>.go`, for example `/api/user/v1/user.go` or `/api/user/v1/user_delete.go`.
- `<module>` is the business/resource boundary. Group related APIs under the same module so they can be maintained together.
- `<version>` must use an explicit compatibility version such as `v1` or `v2`. Use `v1` for the first public version; introduce a new version when a change is not backward compatible.
- Keep one API definition per file by default. Multiple closely related APIs may share a definition file when that matches the repository's established layout.
- API request and response structs must use the `OperationReq` and `OperationRes` naming pattern, such as `GetOneReq/GetOneRes`, `GetListReq/GetListRes`, and `DeleteReq/DeleteRes`.
- Validate the path, version, file organization, and struct names before running `gf gen ctrl`. If any rule is not satisfied, fix the API definitions first; do not generate a controller from a non-conforming definition.
- Define request and response types in the project's API package following GoFrame API conventions and existing versioning/layout.
- Keep controllers thin: bind/validate input, call the service layer, and map the service result to the generated response.
- API request/response types are transport-layer types. They may appear in generated API/controller method signatures, but must not cross into `internal/service`, `internal/service/logic`, DAO, SDK, or other business packages.
- Controller-to-service calls must use the project's service DTOs (currently `internal/service/dto`), such as `<Domain><Operation>In` and `<Domain><Operation>Out`. Map `api/.../v1` request fields into an `In` DTO and map the service `Out` DTO back into the API response in the controller.
- Service interfaces and implementations must not import `api/.../v1`. DAO and SDK code must also remain independent of API request/response structs.
- Do not put SQL, cache access, provider selection, or business workflows in controllers. A request-level distributed lock may be acquired in a Controller when the existing project pattern requires serialization for the same resource; always release it with `defer` and preserve the current lock-key convention.
- Preserve generated controller method signatures and route metadata. Add authorization, transaction, and error handling at the established project boundary.

### DAO

- DAO, `do`, `po`, and related files must be generated by `gf gen dao` from the database schema.
- Treat generated DAO files as immutable generator output: do not manually modify, rename, or delete generated DAO methods or generated model fields.
- DAO is only the raw data-access layer. It may express database queries, persistence operations, transaction binding, and repository-wide data-access conventions, but it must not contain business rules, state transitions, permission decisions, workflow orchestration, external calls, or user-facing error decisions.
- Put all business logic above the DAO, in the Service layer. If a DAO change is needed, update the generator configuration/template or schema and regenerate it; do not patch the generated result directly.
- Keep API and service DTOs out of DAO packages. DAO methods operate on generated `do`/`po` types or the repository's shared data-layer types.
- Use context-aware models and bind the current transaction correctly. Never query through a fresh non-transactional model inside an active transaction.
- Use the project's existing transaction, cache, option, and database Group conventions rather than introducing a second data-access abstraction.

#### Model Data Access

- Service Logic must perform database operations through `github.com/lowe21/lxv/pkg/model`, not generated per-DAO CRUD methods or direct `g.DB`/`gdb.Model` calls.
- Use the typed generic methods with the matching generated `po` type and DAO singleton: `model.FindOne[T]`, `FindAll[T]`, `FindList[T]`, `Exist[T]`, `Count[T]`, `InsertOne[T]`, `UpdateOne[T]`, `DeleteOne[T]`, and `Transaction[T]`.
- Use generated DAO column fields directly (for example, `dao.Menu.MenuId`) with `model.WithUK`, `WithCondition`, `WithOrder`, and `WithInvalidateUK`; do not hard-code column names.
- Generated DAO wrappers must satisfy `model.DAO[T]`: expose the generated column struct, return a transaction-aware `Ctx`, and provide `Entity() *po.T`. Make these generator-template changes and regenerate all affected DAOs; do not hand-edit generated DAO output.
- Use `model.Transaction[T]` for transactional workflows. All DAO calls in its callback must receive the callback context so they bind to the same database transaction. Multi-table writes are permitted only when the DAOs use the same database group; otherwise define an explicit cross-store consistency strategy.
- Preserve every error returned by `model` methods. Do not discard a write error while checking `affected`; check the error first, then interpret `affected == 0` as the relevant not-found, version-conflict, or failed-operation case.
- Use `gdb.Raw` only for intentional database expressions such as atomic increments. Keep predicates in `model.WithUK` and `model.WithCondition` so cache invalidation and transaction behavior remain consistent.

### Service

- Generate service interfaces and registration scaffolding with `gf gen service`.
- In this repository, `internal/service` is the generated service contract/registration layer and `internal/service/logic` is the canonical implementation layer. Keep all business logic in `internal/service/logic`; do not implement workflows in controllers, DAOs, API packages, or generated service interface files.
- Follow the current `internal/service/logic` layout and split implementation methods by business operation/file. Use the existing service implementation as the standard instead of inventing a new service structure.
- Every business method must receive and return service DTOs: `context.Context`, a DTO `In` value, and a DTO `Out` value. For example:

  ```go
  func (b *Business) PackageInfo(
      ctx context.Context,
      in *dto.BusinessPackageInfoIn,
  ) (out *dto.BusinessPackageInfoOut, err error) {
      // business logic
  }
  ```

- Use the naming pattern `<Domain><Operation>In` and `<Domain><Operation>Out`. Do not expose API `Req`/`Res` types from Service methods, and do not use DAO `do`/`po` types as Service contracts.
- Accept `context.Context` as the first parameter for I/O and business methods.
- Keep business rules, validation that depends on business state, transaction orchestration, cache decisions, and SDK calls in the logic implementation. The Service layer may call DAOs and SDKs, but controllers must not bypass Services for business operations.
- Return typed outputs and errors consistently. Distinguish validation failures, not-found results, database failures, and external SDK failures; do not silently convert operational errors to nil results.
- Use `internal/constant` for shared status values, role/type values, limits, and other domain constants. Do not scatter repeated business state strings or numeric limits through logic files.
- All project/business errors must use `github.com/lowe21/lxv/pkg/errcode`. Do not create a local error-code package, ad-hoc sentinel errors, or raw user-facing `errors.New` values for business cases.
- Use the `errcode` constructors and predefined codes for validation, authorization, operation, not-found, and other application errors. GoFrame `gcode` may be used as the underlying framework/category code when required by `errcode`, but it does not replace `lxv/pkg/errcode` for project errors.
- Preserve the original cause when wrapping database, network, or SDK failures; translate it to the project's `errcode` only at the appropriate application boundary. Keep persistence and transport errors distinguishable from validation, authorization, conflict, and not-found outcomes.
- When a lookup may legitimately be absent, follow the established paired-method pattern: an `...OrNil` method returns `(nil, nil)` for absence while the strict method converts absence to the appropriate business error. Do not convert database or external-service failures into nil results.
- Service logic owns conversion between DAO `po`/database values and service DTOs. Keep transport formatting (for example, numeric display strings or API-specific field shapes) in the Controller mapping.

### Transactions and Side Effects

- Use the generated/shared DAO `Transaction` method for multi-write atomicity. Keep all related DAO writes in the same transaction context and return the first error to trigger rollback.
- Do not use goroutines for concurrent database operations on the same GoFrame transaction; `gdb.TX` and the transaction context are not a concurrent data-access boundary.
- Keep cache invalidation and transaction commit behavior delegated to the project's shared DAO/model transaction implementation. Do not manually flush transaction caches from business methods unless the existing abstraction explicitly requires it.
- Treat remote SDK calls and message publication as side effects with explicit failure handling. Decide their transaction ordering in Service Logic and do not hide failures after a database commit.

### Registration and Runtime Wiring

- Follow the repository's blank-import registration pattern. New controllers, listeners, SDK providers, and Service Logic packages must be reachable through the existing `internal/imports` and subsystem aggregator files; do not add ad-hoc initialization from `main` or individual request handlers.
- Keep package `init` functions limited to registration required by the framework or the established subsystem pattern. Do not perform network calls, database writes, or long-running work during package initialization.
- Let the GoFrame server lifecycle handle process shutdown. Start long-lived resources before `server.Run`, register cleanup with `defer`, and let the command return after `server.Run` exits; do not add a trailing `select {}` or duplicate shutdown path to keep the process alive.

### Listeners and Messaging

- Keep scheduled jobs in `internal/worker/task` and RabbitMQ consumers in `internal/worker/queue`. Queue listener code is an adapter boundary: decode the message, apply the established request-level lock when needed, call Service with `internal/service/dto`, and return the error to the messaging framework. Put publishers in the existing Service Logic MQ package.
- Do not put business workflows, database queries, API types, or provider-specific SDK calls in listener adapters. Reuse the Service Logic implementation used by HTTP controllers.
- Register listeners through the existing `github.com/lowe21/lxv/pkg/rabbitmq` registration pattern and blank-import wiring. Do not create a second consumer lifecycle or message registry.

### Third-Party SDKs

- Every third-party SDK integration must use the project's Factory pattern. Do not instantiate a concrete provider directly from Service, Controller, DAO, or business logic code.
- An SDK abstraction must support multiple service providers: define the shared capability interface, define provider-specific options and implementation packages, register each provider with the current Factory, and select the provider through the SDK's configured provider name/options.
- Follow the current project standard under `internal/sdk`: shared API and options at the SDK type level, provider implementations under provider subdirectories, Provider registration during package initialization, and Factory-backed instance caching.
- Provider-specific code must stay behind the shared SDK interface. Business code may depend only on the shared SDK API, never on a concrete provider package.
- Adding a new provider requires a new `internal/sdk/<sdk-type>/<provider>` directory following the existing implementation pattern; it must not modify existing providers or introduce a separate factory/cache mechanism.
- Reuse the shared `github.com/lowe21/lxv/pkg/factory` implementation and existing SDK registration conventions. Do not hand-roll another provider registry, instance cache, or singleflight layer.

## Go Coding Rules

- Generic, cross-layer helper functions that are not part of a specific Service, DAO, Controller, or SDK belong in the root `util` package/directory.
- Split utility implementations by method: one exported utility method per file, with the filename derived from the method name in the repository's established snake-case style. For example, `Unique` belongs in `util/unique.go`.
- Do not place reusable generic helpers in controllers, `internal/service/logic`, DAO packages, or SDK providers merely for convenience. Keep domain-specific logic in its owning layer; only genuinely cross-layer utilities belong in `util`.
- Before adding a helper, abstraction, cache wrapper, error helper, conversion function, or other utility, search the GoFrame APIs and `github.com/lowe21/lxv` packages first. Prefer the existing framework/library implementation and the repository's established wrapper over new local code.
- Do not reinvent functionality already provided by GoFrame or `github.com/lowe21/lxv`. Add a new `util` method only when the existing APIs do not cover the requirement and the helper has clear cross-layer value.
- When an existing helper is almost suitable, adapt the call site or add a narrow project-specific wrapper with a documented reason; do not copy framework/library implementations into the project.
- Keep each business operation in one Service Logic method by default. Do not extract private methods for one-off steps or split a workflow merely to shorten the method; extract a helper only when its behavior is genuinely reused.
- When a workflow must be composed from multiple independently meaningful business operations, expose each operation through the typed `internal/service` interface and implement it in `internal/service/logic`; invoke it through `service.<Domain>()`. Do not split a workflow into private fragments to bypass the Service contract.
- Keep related Service Logic methods and files near their owning business operation, and use names that describe the business behavior.
- All Go source files must satisfy `gofmt` formatting. After editing Go files, run `gofmt -w` on every changed Go file and review the resulting diff; do not rely on manual formatting.
- Use idiomatic Go naming. Prefer short, precise names and avoid redundant `Get` prefixes when the method name is already an accessor.
- Use the project's error-code and wrapping conventions. Preserve the original error for logs and diagnostics; add user-facing messages only at the application boundary.
- Avoid package-level mutable state unless it is initialized safely with `sync.OnceValue`, an immutable value, or an explicitly synchronized cache.
- Do not share mutable option maps or configuration pointers between calls. Clone defaults before applying request-specific overrides.
- Keep functions focused and avoid speculative abstractions. Reuse existing GoFrame and project helpers before adding new utilities.
- Use standard library and Go 1.27 features only when they improve clarity or safety; do not use a new feature merely for novelty.
- Do not change public names or generated method contracts casually. If a rename is necessary, update all call sites and explain the compatibility impact.

## Verification

After implementation and regeneration:

```bash
gofmt -w <changed-go-files>
go test ./...
go vet ./...
```

For changes involving shared state, transactions, caches, factories, or concurrent handlers, also run the narrowest useful race test:

```bash
go test -race ./<affected-packages>
```

Review generated diffs for accidental overwrites, stale files, wrong package paths, missing registrations, and API/DAO/service contract mismatches. Do not claim completion until generation and verification have succeeded, or clearly report the blocking prerequisite.
