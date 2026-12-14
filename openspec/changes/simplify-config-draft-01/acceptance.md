# Приёмка draft-01

## Результат

Реализован только строковый `version: "draft-01"`. Строковые и числовые 1/2
отклоняются. Код, CLI, self-config, документация и инструкции переведены на новый
контракт. Главные baseline specs не синхронизированы; change не архивирован.
Публикация/tag/push не выполнялись.

Приведённые ниже функциональные проверки были успешны на этапе этого change.
**Полный quality gate пока не закрыт.** Последующий запуск golangci-lint через
`go run` выполнился, но нашёл 862 замечания в совокупном рабочем дереве;
задача 10.2 остаётся открытой. См. [отчёт запуска](../add-ast-layer-dependencies/golangci-lint.md).

## Выполненные команды

- `go test -count=1 ./...`: успешно; 149 успешных test/subtest событий в JSON-отчёте.
- `go test -race -count=1 ./...`: успешно.
- `go vet ./...`: успешно.
- `go build -o /tmp/opencode/golangarch-lint-draft-01 ./cmd/golangarch-lint`: успешно.
- Self-lint в text/JSON: 0 errors, 0 warnings.
- Повторные `docs`: идентичное содержимое; GOLANGARCH.md проверяется golden-тестом.
- Повторный `go mod tidy`: без изменений; Go directive остаётся 1.25.0.
- Production dependency graph: stdlib и yaml.v3; x/tools, types/SSA/callgraph и migrations/signatures отсутствуют.
- `openspec validate --all --strict --no-interactive`: успешно.
- Ссылки активной документации и `git diff --check`: успешно.

Использован доступный Go 1.26.0 toolchain из module cache, поскольку `go` не
находился в стандартном PATH. Runtime-бинарник отдельно проверен без Go в PATH,
с GOPROXY=off и разными GOOS/GOARCH.

## Компактность и собственная архитектура

`.golangarch.yml`: **351 → 66 физических строк**, 59 непустых в новом файле.
Рабочая цель ≤175 выполнена без allow-all обхода:

- CLI entry содержит только main, без дополнительных top-level функций.
- DTO не импортируют config: Selection/Scope обобщены по policy types.
- Helpers допускают только stdlib и filename-bound functions.
- Config/controller сохраняют исключения factory/error файла и type-bound methods.
- VersionCurrent разрешён отдельным точным version.go правилом.
- Сервисы ограничены package.go/run.go; публичный метод — Run, остальные методы private.
- Mutation tests проверяют запрещённый import, чужой receiver, лишний source path,
  недопустимые var и type.

## Mapping приёмочных случаев

Имена относятся к постоянным тестам репозитория; для R02/R03 также указаны
повторяемые команды или review артефакта. Это mapping проверок, не утверждение,
что текстовый сценарий OpenSpec сам является исполняемым тестом.

| ID | Проверка |
| --- | --- |
| V01 | config.TestConfig/V01; main.TestArgumentsAndVersion |
| V02 | config.TestConfig/V02 |
| V03 | config.TestConfig/V03 |
| V04 | config.TestConfig/V04; scope.TestSelection/L04 |
| V05 | config.TestConfig/V05/cycle |
| V06 | scope.TestSelection/V06; controller.TestPipeline/V06 |
| G01 | helpers.TestGlob |
| G02 | helpers.TestGlob; config.TestLoad |
| G03 | scope.TestSelection/G03 |
| S01 | scope.TestSelection/S01/file-only; TestScanBoundaries |
| S02 | scope.TestSelection/S02 |
| S03 | scope.TestSelection/S03/file и S03/leaf |
| S04 | scope.TestSelection/S04 и S04/nested; controller.TestPipeline/P03/nested |
| S05 | scope.TestSelection/S05 |
| S06 | scope.TestSelection/S06; main.TestReports/warning |
| S07 | controller.TestPipeline/S07; main.TestReports/mixed |
| S08 | scope.TestSelection/S08 |
| S09 | scope.TestSelection/S09/fallbacks и S09/mixed |
| S10 | scope.TestSelection/S10 |
| S11 | scope.TestSelection/S11 |
| S12 | scope.TestSelection/S12 |
| L01 | scope.TestSelection/L01; controller.TestPipeline/L01 и L01/independent |
| L02 | scope.TestSelection/L02; controller.TestPipeline/L02; TestScanBoundaries |
| L03 | config.TestConfig/L03; controller.TestDeclarationDefaults; TestPipeline/L01 |
| L04 | scope.TestSelection/L04 и S11 |
| L05 | controller.TestPipeline/L05 и L05/main |
| D01 | controller.TestDeclarationDefaults: все четыре вида × missing/null/[]/["*"] |
| D02 | controller.TestPolicies/D02/types и D02/grouped |
| D03 | controller.TestPolicies/D03 |
| D04 | controller.TestPolicies/D04/value, pointer, generic, generic-list, other |
| D05 | controller.TestPolicies/D05/public и D05/whole |
| D06 | helpers.TestPrefix; controller.TestPolicies/D06 |
| D07 | helpers.TestPrefix; controller.TestPipeline/D07 |
| I01 | controller.TestPipeline/I01/empty, allow, missing, mapping |
| I02 | controller.TestPipeline/I02/stdlib, deny, domainless |
| I03 | config.TestLoad; config.TestConfig/I03 |
| I04 | controller.TestPipeline/I04 и I04/blank-dot |
| I05 | controller.TestPipeline/I05 |
| I06 | controller.TestPolicies/I06; main.TestStandaloneBinary |
| P01 | controller.TestPipeline/P01 |
| P02 | controller.TestPipeline/P02; main.TestReports/syntax |
| P03 | controller.TestPipeline/P03, P03/unselected, P03/nested |
| P04 | controller.TestPipeline/P04; main.TestStandaloneBinary |
| P05 | main.TestStandaloneBinary |
| P06 | controller.TestParseOnce |
| C01 | main.TestReports; testdata/clean.json и warning.json |
| C02 | main.TestReports: clean/warning/error/mixed/syntax |
| C03 | main.TestArgumentsAndVersion |
| T01 | templater.TestEquivalentInstructions |
| T02 | main.TestDocs |
| T03 | templater.TestEquivalentInstructions; TestSelfInstructionsGolden |
| R01 | controller.TestSelfMutations; self-lint; измерение self-config |
| R02 | go list -deps ./cmd/golangarch-lint; повторное tidy; проверка production imports |
| R03 | controller.TestDocumentedConfigurations; review docs/release-draft-01.md |

## Оставшаяся проверка

Отсутствие установленного бинарника обходится запуском через `go run`.
Проверка с проектной конфигурацией выполнена на текущем рабочем дереве:
`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./...`
вернула код 1 и 862 замечания. Требуется устранить замечания и повторить
проверки. Никакие линтеры или правила не отключались; успешная полная приёмка
и archive не заявляются.
