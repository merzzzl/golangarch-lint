# Tasks

Исходная точка: реализованный `simplify-config-draft-01`, включая существующие незакоммиченные изменения. Контракты — в `specs/`, решения — в `design.md`. Задачи выполняются без отката предыдущей работы, автоматической архивации или публикации.

## 1. Пакетные selectors rules

- [x] 1.1 Добавить синтаксическую валидацию верхних пакетных selectors и ошибку для literal .go/файловых glob, сохранив файловый layout; проверить config-тестами с адресами rules[i].for и положительными layout.for.
- [x] 1.2 Перестроить scope selection по непосредственным каталогам пакетов без ancestor/file matching; проверить scope-тестами exact package, *, **, root ., container directory и отсутствие неявного захвата подпакетов.
- [x] 1.3 Сохранить локальные exclude, независимые совпавшие rules, dedup и fallback/overlap; проверить scope-тестами и ошибкой lint для literal existing non-Go file selector.
- [x] 1.4 Заменить затронутые fixtures controller/scope, использовавшие root file selectors или неявную рекурсию, новыми пакетными правилами; проверить прежние source-only гарантии parse-once, excluded invalid source и platform variants через go test соответствующих пакетов.
- [x] 1.5 Обновить docs/scope.md и пакетные формулировки templater с тестами; проверить, что examples для exact package и ** различаются, а layout не расширяет набор пакетов.

## 2. Схема AST и принадлежность слоям

- [x] 2.1 Добавить строгие Config.AST/ASTRule только с name/for/depends; проверить config-тестами default/empty ast, malformed types, неизвестное dependes и сохранение единственной строковой версии draft-01.
- [x] 2.2 Валидировать unique nonempty names, пакетный for, forward/self references и точные depends; проверить таблицей позитивных/негативных config-тестов без загрузки Go-пакетов.
- [x] 2.3 Построить индекс package→layer и общую проверку permissions из design D1; проверить unit-тестами duplicate selectors, overlap разных слоёв, same-package, same-layer с/без self, unassigned caller/target и внешние пакеты.
- [x] 2.4 Описать ast-схему и defaults в docs/configuration.md и новом docs/ast.md; проверить согласованность примеров с config-тестами, отдельно отметив обычный glob без AST fallback.

## 3. Изолированная typed-загрузка

- [x] 3.1 Подключить совместимую с go 1.25 версию x/tools для packages/SSA/VTA, сохранив go directive; проверить module metadata, go mod tidy и успешную сборку без возврата старых signatures/migration.
- [x] 3.2 Создать astcheck Service.Run и подключить controller opt-in без изменения source DTO на typed x/tools-структуры; проверить инструментированными тестами отсутствие loader при missing/empty ast и успешный AST-only запуск с rules: [].
- [x] 3.3 Реализовать единый typed load выбранных слоёв с контекстом остальных активных пакетов корневого модуля; проверить local fixture с DI из composition root вне слоёв, библиотекой без main и фактическими package/type load errors.
- [x] 3.4 Сохранить активную Go-среду, Tests:false и early success пустого AST selection; проверить fixtures GOOS/build tags, исключение test variants, no-match без loader и отсутствие влияния rules.exclude на обязательную typed-загрузку.
- [x] 3.5 Документировать отдельный typed snapshot, toolchain/dependency requirements и пределы текущей сборки в docs/architecture.md и docs/ast.md; проверить controller-регрессию source-only без доступных dependencies.

## 4. Импорты и использование символов

- [x] 4.1 Проверять typed source imports по permissions с отдельной AST-диагностикой; проверить fixtures alias/dot/blank imports и независимость imports deny от ast allow и наоборот.
- [x] 4.2 Проверять функции/методы как значения, vars и consts по объявляющим пакетам; проверить local fixture без вызова символов и внутрипакетное исключение.
- [x] 4.3 Проверять явные и inferred named types, aliases, generic arguments и контейнерные/signature оболочки с cycle guards; проверить fixtures возвращаемого чужого типа, alias/re-export и отсутствие транзитивного обхода скрытых полей named struct.
- [x] 4.4 Добавить стабильные позиции/адреса ast[i], kind и dedup для symbol/import edges, описать границы в docs/ast.md и docs/imports.md; проверить diagnostics assertions и повторяемость отчёта.

## 5. Непосредственные concrete call targets

- [x] 5.1 Построить SSA всех функций typed context с поддержкой generics и static callees; проверить прямые вызовы, методы, generics и неиспользуемую функцию библиотечного слоя.
- [x] 5.2 Подключить value-flow refinement interface invokes и function values вместо окончательных CHA-all-implementers целей; проверить fixtures с передачей через constructor/parameter, field, return и interface conversion.
- [x] 5.3 Добавить регрессию двух implementers с единственным различимым потоком и несколько возможных целей; проверить отсутствие ложной зависимости на неиспользуемый implementer и error при найденной запрещённой цели.
- [x] 5.4 Проверять только непосредственные переходы с корректной обработкой wrappers/closures/method values; проверить A→C→B при разрешённых переходах и запрет A→interface(B) без source import B, не приписывая synthetic init транзитивные вызовы.
- [x] 5.5 Реализовать ast-call-unresolved для неизвестных/частично известных динамических целей без подавления найденных errors; проверить open interface parameter, unknown function value и сочетание known forbidden target с unknown remainder.
- [x] 5.6 Объяснить possible-target semantics и ограничения VTA/reflection/unsafe в docs/ast.md; проверить, что diagnostics показывают concrete target package/layer, а не только имя интерфейса.

## 6. Комментарии-подсказки для одного вызова

- [x] 6.1 Разобрать непрерывный //-блок: обязательное пояснение, точный golangarch:ast depends и непустые package paths; проверить unit-тестами валидный многострочный блок, gofmt round-trip, пустые части и неизвестные формы.
- [x] 6.2 Привязать блок только к непосредственному следующему оператору с единственным фактическим вызовом; проверить return/assignment/expression/go/defer, type conversions, несколько/вложенные вызовы, пустую строку, промежуточный оператор и неприменение ко второму вызову.
- [x] 6.3 Разрешать ${root} через корневой module path и добавлять объявленные пакеты в контекст загрузки без повторного typed load; проверить fixtures пакета вне автоматического import graph, неизвестного пакета, filesystem path, .go, glob, traversal и неизвестного placeholder.
- [x] 6.4 Добавлять hint targets к автоматически найденным, применять общий depends и заменять unresolved warning только для принятой подсказки; проверить allowed/forbidden declarations, same-package hint, self-layer requirement и невозможность скрыть найденную запрещённую цель.
- [x] 6.5 Выдавать ast-hint-invalid error без подавления warning для неправильных блоков; проверить общий report и отсутствие package/function-wide подавления.
- [x] 6.6 Добавить точный формат и доверительную семантику подсказки в docs/ast.md, без nolint/from/inline variants; проверить пример fixture, совпадающий с документацией.

## 7. CLI, инструкции и self-policy

- [x] 7.1 Проверить end-to-end CLI text/JSON для ast errors/warnings, exit codes, counters, rule provenance и сортировки; добавить постоянные CLI/integration assertions, включая warning-only успех и operational loader failure.
- [x] 7.2 Генерировать отдельные инструкции по слоям и условное описание source-only/typed режима; проверить templater-тестами self-depends, unassigned targets, hints и отсутствие loader при docs на некомпилируемом проекте.
- [x] 7.3 Обновить README.md, docs/README.md, docs/usage.md и ссылки на docs/ast.md; проверить, что примеры используют только draft-01, package selectors и согласованный multiline comment.
- [x] 7.4 Точечно обновить .golangarch.yml для нового сервиса/x-tools без общего ослабления правил и перегенерировать GOLANGARCH.md; проверить self-lint с нулём errors/warnings и deterministic docs regeneration.

## 8. Сквозная приёмка

- [x] 8.1 Прогнать go test -count=1 ./... со всеми старыми и новыми fixture-тестами; зафиксировать результат и соответствие сценариям пяти delta specs в acceptance.md этого change.
- [x] 8.2 Прогнать go test -race -count=1 ./... и go vet ./...; зафиксировать результаты либо конкретный блокер, не отмечая невыполненную проверку завершённой.
- [x] 8.3 Собрать CLI и проверить реальные lint/docs запуски на репозитории и локальных AST-fixtures, включая rules: [], пустой ast и интерфейсный запрет; сохранить краткий результат в acceptance.md.
- [x] 8.4 Выполнить доступную проектную golangci-lint проверку; при отсутствии инструмента записать блокер и оставить задачу открытой, не закрывая заодно прежнюю задачу 10.2 другого change.
- [x] 8.5 Выполнить openspec validate add-ast-layer-dependencies --strict и проверить diff на отсутствие откатов чужих изменений/старых механизмов; записать итог и порядок последующей синхронизации specs.

## Workflow follow-up

- После отдельного запроса пользователя синхронизировать/архивировать `simplify-config-draft-01` раньше `add-ast-layer-dependencies`; этот порядок нужен для последовательных MODIFIED requirements.
- Commit, push, release и публикация не входят в этот change без отдельного запроса.
