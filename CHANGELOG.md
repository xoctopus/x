
<a name="HEAD"></a>
## [HEAD](https://github.com/xoctopus/x/compare/v0.6.4...HEAD) (0001-01-01)


<a name="v0.6.4"></a>
## [v0.6.4](https://github.com/xoctopus/x/compare/v0.6.3...v0.6.4) (2026-11-29)

### BREAKING CHANGE


- HasIdentifierCode (CodeIdentifier) is replaced by HasKeyCode (CodeKey).
- HasHintCode (CodeHint) is replaced by HasTitleCode (CodeTitle).
- New HasStatusCode (CodeStatus() int); codex does not interpret it.
- Error: Code() int64 becomes CodeValue(); Detail() becomes CodeDetail();
  CodeKey, CodeTitle and CodeStatus are added.
- CodableError[C]: CodeValue() C becomes Code() C.

Wrap and Wrapf no longer append the cause to args. Error() formats the
detail and the cause separately, so a cause or detail containing format
verbs (such as `%s`) is kept verbatim.


<a name="v0.6.3"></a>
## [v0.6.3](https://github.com/xoctopus/x/compare/v0.6.2...v0.6.3) (2026-11-19)

### Feat

* **sfid:** merge standalone sfid into x/sfid


<a name="v0.6.2"></a>
## [v0.6.2](https://github.com/xoctopus/x/compare/v0.6.1...v0.6.2) (2026-11-13)

### Feat

* **logx:** merge standalone logx into x/logx


<a name="v0.6.1"></a>
## [v0.6.1](https://github.com/xoctopus/x/compare/v0.6.0...v0.6.1) (2026-11-11)

### BREAKING CHANGE


Error is no longer generic; Code() returns int64 instead of the typed code, CodeValue() returns the typed code instead of any, and Valuer is removed


<a name="v0.6.0"></a>
## [v0.6.0](https://github.com/xoctopus/x/compare/v0.5.9...v0.6.0) (2026-10-29)

### Chore

* update CHANGELOG
* bump go to 1.27.3 and enable modernize linter

### BREAKING CHANGE


code types based on uint are no longer accepted by Code


<a name="v0.5.9"></a>
## [v0.5.9](https://github.com/xoctopus/x/compare/v0.5.8...v0.5.9) (2026-09-05)

### Docs

* **skills:** split testx SKILL.md description into multiple lines


<a name="v0.5.8"></a>
## [v0.5.8](https://github.com/xoctopus/x/compare/v0.5.7...v0.5.8) (2026-08-28)

### Chore

* bump Go to 1.27.0

### Docs

* update CHANGELOG


<a name="v0.5.7"></a>
## [v0.5.7](https://github.com/xoctopus/x/compare/v0.5.6...v0.5.7) (2026-08-24)

### Docs

* **chanx:** archive package and point to concx/pkg/chanx


<a name="v0.5.6"></a>
## [v0.5.6](https://github.com/xoctopus/x/compare/v0.5.5...v0.5.6) (2026-08-20)

### Feat

* **contextx:** provider FromOrDefault


<a name="v0.5.5"></a>
## [v0.5.5](https://github.com/xoctopus/x/compare/v0.5.4...v0.5.5) (2026-07-30)

### Chore

* **deps:** bump lint actions

### Doc

* update CHANGELOG
* **enumx:** add doc comments
* **testx:** add agent spec and skills


<a name="v0.5.4"></a>
## [v0.5.4](https://github.com/xoctopus/x/compare/v0.5.3...v0.5.4) (2026-07-17)

### Refact

* **docx:** remove v2 implements


<a name="v0.5.3"></a>
## [v0.5.3](https://github.com/xoctopus/x/compare/v0.5.2...v0.5.3) (2026-07-16)

### Refact

* **codex:** remove Message requirement for codex.Error


<a name="v0.5.2"></a>
## [v0.5.2](https://github.com/xoctopus/x/compare/v0.5.1...v0.5.2) (2026-07-15)

### Feat

* **docx:** add v2 for enriching comment parsing
* **iterx:** iterx.OrderedMapOf


<a name="v0.5.1"></a>
## [v0.5.1](https://github.com/xoctopus/x/compare/v0.5.0...v0.5.1) (2026-07-13)

### Feat

* **chanx:** add observer and subject patterns for channel communication
* **iterx:** enrich iterx


<a name="v0.5.0"></a>
## [v0.5.0](https://github.com/xoctopus/x/compare/v0.4.9...v0.5.0) (2026-07-13)

### Docs

* update changelog
* add ci workflow and update readme

### Feat

* **misc:** defer error collector
* **testx:** Behavior-Driven Development testing and enrich assertions

### Fix

* **testx:** ExpectPanic failure position

### Test

* **textx:** update unit test


<a name="v0.4.9"></a>
## [v0.4.9](https://github.com/xoctopus/x/compare/v0.4.8...v0.4.9) (2026-06-16)

### Feat

* **slicex:** add slicex.Filter


<a name="v0.4.8"></a>
## [v0.4.8](https://github.com/xoctopus/x/compare/v0.4.7-rc3...v0.4.8) (2026-06-06)

### Feat

* universal enumx.EnumValues for oas generating


<a name="v0.4.7-rc3"></a>
## [v0.4.7-rc3](https://github.com/xoctopus/x/compare/v0.4.7-rc2...v0.4.7-rc3) (2026-06-03)

### Doc

* update CHANGELOG

### Feat

* **docx:** doc provider
* **slicex:** add mapping and filter mapping


<a name="v0.4.7-rc2"></a>
## [v0.4.7-rc2](https://github.com/xoctopus/x/compare/v0.4.7-rc1...v0.4.7-rc2) (2026-06-02)

### Feat

* **contextx:** context provider


<a name="v0.4.7-rc1"></a>
## [v0.4.7-rc1](https://github.com/xoctopus/x/compare/v0.4.6...v0.4.7-rc1) (2026-05-28)

### Fix

* tag parse options. tag parsing offset


<a name="v0.4.6"></a>
## [v0.4.6](https://github.com/xoctopus/x/compare/v0.4.5...v0.4.6) (2026-05-28)

### Feat

* tag parse options


<a name="v0.4.5"></a>
## [v0.4.5](https://github.com/xoctopus/x/compare/v0.4.4...v0.4.5) (2026-04-22)

### Chore

* urlx add default ports for components
* go fix for mordernization
* go fix for mordernization

### Doc

* update CHANGELOG

### Feat

* **codex:** add AsCode and Is
* **contextx:** context provider FromOr
* **reflectx:** user defined option splitter


<a name="v0.4.4"></a>
## [v0.4.4](https://github.com/xoctopus/x/compare/v0.4.3...v0.4.4) (2026-03-11)

### Fix

* **reflectx:** fix Indirect


<a name="v0.4.3"></a>
## [v0.4.3](https://github.com/xoctopus/x/compare/v0.4.2...v0.4.3) (2026-03-11)

### Fix

* deref an interface


<a name="v0.4.2"></a>
## [v0.4.2](https://github.com/xoctopus/x/compare/v0.4.1...v0.4.2) (2026-03-09)

### Feat

* remove initializer. use confx/pkg/types.Init instead


<a name="v0.4.1"></a>
## [v0.4.1](https://github.com/xoctopus/x/compare/v0.4.0...v0.4.1) (2026-03-09)

### Ci

* update Makefile
* update Makefile
* update Makefile

### Feat

* **textx:** url parse with inline option


<a name="v0.4.0"></a>
## [v0.4.0](https://github.com/xoctopus/x/compare/v0.3.8...v0.4.0) (2026-03-08)

### Doc

* update CHANGELOG


<a name="v0.3.8"></a>
## [v0.3.8](https://github.com/xoctopus/x/compare/v0.3.7...v0.3.8) (2026-03-04)

### Doc

* update CHANGELOG

### Feat

* **urlx:** a more user-friendly URL parser, modifier and builder


<a name="v0.3.7"></a>
## [v0.3.7](https://github.com/xoctopus/x/compare/v0.3.6...v0.3.7) (2026-03-01)

### Feat

* **container:** add Range for Queue and Stack


<a name="v0.3.6"></a>
## [v0.3.6](https://github.com/xoctopus/x/compare/v0.3.5...v0.3.6) (2026-03-01)


<a name="v0.3.5"></a>
## [v0.3.5](https://github.com/xoctopus/x/compare/v0.3.4...v0.3.5) (2026-02-26)

### Chore

* update ci config and changelog
* use errors.AsType to assert error

### Doc

* update CHANGELOG

### Feat

* **slicex:** add slicex.Map for converting slice to map


<a name="v0.3.4"></a>
## [v0.3.4](https://github.com/xoctopus/x/compare/v0.3.3...v0.3.4) (2026-02-24)

### Chore

* regen changelog

### Feat

* **textx:** textx.SetDefault to initialize by original value and url tags


<a name="v0.3.3"></a>
## [v0.3.3](https://github.com/xoctopus/x/compare/v0.3.2...v0.3.3) (2026-02-23)

### Chore

* **deps:** bump go1.26

### Doc

* update CHANGELOG


<a name="v0.3.2"></a>
## [v0.3.2](https://github.com/xoctopus/x/compare/v0.3.1...v0.3.2) (2026-02-13)

### Chore

* add no checkers warning


<a name="v0.3.1"></a>
## [v0.3.1](https://github.com/xoctopus/x/compare/v0.3.0...v0.3.1) (2026-02-13)

### Chore

* alias bdd.TB as testing.TB

### Doc

* update CHANGELOG


<a name="v0.3.0"></a>
## [v0.3.0](https://github.com/xoctopus/x/compare/v0.2.12...v0.3.0) (2026-02-05)

### Feat

* **contextx:** generic context provider
* **slicex:** range slice elements to converted values


<a name="v0.2.12"></a>
## [v0.2.12](https://github.com/xoctopus/x/compare/v0.2.11...v0.2.12) (2026-01-19)

### Chore

* format config and regen

### Ci

* regen project configurations

### Feat

* **testx:** add bdd for Behavior-Driver Development


<a name="v0.2.11"></a>
## [v0.2.11](https://github.com/xoctopus/x/compare/v0.2.10...v0.2.11) (2026-01-05)

### Ci

* add makefile changelog gen entry and regen changelog

### Doc

* add changelog

### Feat

* **slicex:** unique mapping for keys and values


<a name="v0.2.10"></a>
## [v0.2.10](https://github.com/xoctopus/x/compare/v0.2.9...v0.2.10) (2026-01-03)

### Feat

* **misc:** defer error collection


<a name="v0.2.9"></a>
## [v0.2.9](https://github.com/xoctopus/x/compare/v0.2.8...v0.2.9) (2026-01-02)

### Feat

* **stringsx:** random n


<a name="v0.2.8"></a>
## [v0.2.8](https://github.com/xoctopus/x/compare/v0.2.7...v0.2.8) (2025-12-31)

### Feat

* docx


<a name="v0.2.7"></a>
## [v0.2.7](https://github.com/xoctopus/x/compare/v0.2.6...v0.2.7) (2025-12-30)

### Chore

* add linter and fixing


<a name="v0.2.6"></a>
## [v0.2.6](https://github.com/xoctopus/x/compare/v0.2.5...v0.2.6) (2025-12-28)

### Feat

* **slicex:** unique mapping


<a name="v0.2.5"></a>
## [v0.2.5](https://github.com/xoctopus/x/compare/v0.2.4...v0.2.5) (2025-12-25)

### Feat

* **testx:** add assertion for codex.Error


<a name="v0.2.4"></a>
## [v0.2.4](https://github.com/xoctopus/x/compare/v0.2.3...v0.2.4) (2025-12-21)

### Fix

* **flagx:** use generic underlyings


<a name="v0.2.3"></a>
## [v0.2.3](https://github.com/xoctopus/x/compare/v0.2.2...v0.2.3) (2025-12-16)

### Feat

* **flagx:** add flag bit marker


<a name="v0.2.2"></a>
## [v0.2.2](https://github.com/xoctopus/x/compare/v0.2.1...v0.2.2) (2025-12-08)

### Feat

* remove quoted option value


<a name="v0.2.1"></a>
## [v0.2.1](https://github.com/xoctopus/x/compare/v0.2.0...v0.2.1) (2025-12-02)

### Chore

* remove gomega dependencies
* bump dependencies and adaption
* use codex.Error
* bump dependencies

### Ci

* use latest go ci env
* update Makefile
* update Makefile

### Feat

* **contextx:** non-override option
* **initializer:** add universal initializer
* **reflectx:** DerefPointer
* **slicex:** equivalent slice
* **syncx:** new syncx.Set with initial keys and add once_override

### Fix

* t.Helper in ExpectPanic
* **syncx:** NewSet instead pointer return

### Refact

* remove too mach dependencies

### Test

* **syncx:** fix unit test


<a name="v0.2.0"></a>
## [v0.2.0](https://github.com/xoctopus/x/compare/v0.1.2...v0.2.0) (2025-10-23)

### Chore

* remove gen tools
* remove gomega and mapx
* clean code
* **ci:** pretty Makefile

### Ci

* add codecov.yaml
* add codecov.yaml
* update Makefile
* remove golangci-lint and update modules
* update Makefile

### Doc

* **contextx:** add doc and benchmark testing

### Feat

* upgrade modules
* **iterx:** a extended pkg for std iter
* **mapx:** removed, use syncx.Map
* **must:** assertion with F, Wrap, WrapF
* **must:** add must.Success must.OK
* **reflectx:** use stringsx validations
* **slicex:** add slicex.Unique
* **slicex:** remove slicex
* **stringsx:** common reg validations
* **stringsx:** common reg expressions
* **syncx:** typed sync.map
* **syncx:** update syncx Map/Set/Pool
* **testx:** add matcher Succeed/Failed
* **testx:** add assertion Succeed and Failed
* **testx:** a unit testing tool like gomega
* **textx:** support ptr implements of TextMarshaler

### Fix

* **reflectx:** fix CanElem
* **reflectx:** improve key's validations
* **stringsx:** fix flag name regex
* **testx:** fix Matcher BeNil

### Test

* add unit test
* **reflectx:** replace to testx
* **reflectx:** use ExceptPanic
* **reflectx:** add unit tests
* **stringsx:** add single letter test case


<a name="v0.1.2"></a>
## [v0.1.2](https://github.com/xoctopus/x/compare/v0.1.1...v0.1.2) (2025-09-21)

### Chore

* **ci:** update go version in ci.yml

### Feat

* **slicex:** slice mapping

### Fix

* **testx:** recover assertion

### Test

* **reflectx:** pretty unit tests


<a name="v0.1.1"></a>
## [v0.1.1](https://github.com/xoctopus/x/compare/v0.1.0...v0.1.1) (2025-09-21)

### Ci

* remove lint step in ci flow
* remove golangci-lint ci flow and bump go to 1.24
* add golangci-lint ci flow

### Feat

* **reflectx:** structure tag parsing with flag has options


<a name="v0.1.0"></a>
## v0.1.0 (2025-06-01)

### Build

* update ci.yml and Makefile
* fix Makefile on `report` entry

### Chore

* upgrade go.mod dependencies
* typo
* upgrade dependencies
* update readme
* add make and ci

### Ci

* upgrade actions/checkout and actions/setup-go
* tags trigger ci workflow

### Doc

* reference badge

### Docs

* update README

### Feat

* upgrade dependencies
* **contextx:** cleanup and add context composer
* **contextx:** context composer
* **contextx:** generic context injector and loader
* **mapx:** add mapx.Exists
* **mapx:** add enhanced map implements with map[k]v and sync.Map
* **misc:** strings helper
* **misc:** must util funcs
* **reflectx:** indirectNew to allocate and return the deepest indirect reflect value
* **reflectx:** fix struct tag parsing
* **reflectx:** hack unexported struct field
* **reflectx:** type assert and casting
* **reflectx:** add reflectx.DeepCopy and reflectx.Clone for value copy and remove reflectx.Set
* **reflectx:** reflectx
* **reflectx:** improve IsZero, more stricter
* **reflectx:** check if reflect.Type can call Elem without panic
* **reflectx:** add reflectx.DeepCopy and Clone for value copy
* **reflectx:** add Set function to shallow copy reflect.Value
* **reflextx:** add `IsNumeric` `IsInteger` and `IsFloat` functions
* **resultx:** add resultx for universal function result handler
* **resultx:** add result Succeed and Failed methods
* **resultx:** function results handler
* **textx:** add MarshalURL and UnmarshalURL for conversion between url.Value and struct
* **textx:** add simple text (de)serializer
* **textx:** use fmt.Sscan to parse numeric types from string to support multi numerical bases input
* **typex:** support generic types
* **typex:** typex for univeral reflect and go type abstract
* **typex:** generic supported
* **universe:** add universe type parse by reflect.Type and type string

### Fix

* **mapx:** simplify Map.LoadEq and Map.LoadEqs
* **reflectx:** reflectx.IndirectNew
* **reflectx:** fix ParseTagKeyAndFlags
* **textx:** use ParseFlags for tag parsing
* **textx:** scan MarshalText implements from both interface and addr.interface
* **textx:** fix textx.UnmarshalText
* **textx:** fix text.UnmarshalText
* **textx:** fix textx.UnmarshalText to check if the value can be set

### Refactor

* move typex to xoctpus/typex
* remove universe
* move x/typex/internal x/internal
* rename module, migrated to xoctopus
* **reflectx:** add struct tag parsing to Flags
* **stringsx:** move x/misc/stringsx => x/stringsx

### Style

* code format

### Test

* add tests for fuctions with multi type parameters
* fix must unit test
* **reflectx:** update unit test
* **reflextx:** fix unit test
* **resultx:** add unit test
* **resultx:** update unit tests
* **textx:** fix texts unit tests

