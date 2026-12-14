# Design

## Context

Мотивация и полный scope: [proposal.md](proposal.md). Поведенческий контракт: [delta specs](specs/).

Наблюдаемое устройство:

- `internal/config/config.go` хранит числовой Version, автоматически мигрирует v1 и запрещает потенциально пересекающиеся scope.
- `internal/services/scope/run.go` выбирает directory/file rules, причём file rules заменяют directory rules; ignore root-relative.
- `internal/services/layout/run.go` объединяет filesystem modes, обязательные filenames, name/receiver/single binding и советы объединения.
- Declaration-сервис работает с простыми именами и exported/unexported. `helpers.ReceiverName` уже распознаёт pointer/generic receiver.
- Controller загружает `go/packages`, AST и типы; imports-сервис строит SSA/CHA/VTA.
- CLI содержит lint/docs/migrate, отчёты и коды `0/1/2`. Templater жёстко описывает старую схему.
- `go.mod` требует Go 1.25.0, x/tools и yaml.v3. Постоянных Go-тестов нет. Release automation и поля версии бинарника нет.
- Собственный конфиг содержит 351 строку. Оценка около 2000 строк для других проектов получена от пользователя; соответствующего реального fixture здесь нет.

## Goals / Non-Goals

**Goals**

- Один понятный механизм выбора путей, один механизм layout, один imports-фильтр.
- Отдельные небольшие тестируемые операции: YAML validation, glob matching, context selection, AST inventory, policy evaluation.
- Сохранить layout/declaration/import нарушения независимыми; сохранить JSON/text и exit codes.
- Убрать необходимость загружать зависимости и собирать проект для архитектурной проверки.
- Сделать условия приёмки воспроизводимыми в репозитории и прослеживаемыми до specs.

**Non-Goals**

- Не сохранять legacy schemas, migrate CLI, signatures, SSA или старый self-lint контракт целиком.
- Не добавлять shell interpreter, regex, extglob, macro language, custom cyclic reference engine, implicit inheritance.
- Не проверять корректность типов, существование receiver type или сборку проекта.
- Не добавлять `--version`, реестр шаблонов, зависимости на внешние presets или release automation.
- Не создавать git tag, GitHub release, не публиковать бинарники в рамках планирования или обычной реализации без отдельного разрешения.

## Decisions

### D1. Новый формат, а не третья ветка совместимости

Использовать только YAML-строку `version: "draft-01"`. Идентификатор публикации тот же; строка `"1"` тоже отклоняется согласно последнему уточнению пользователя.

Обычного `Version string` недостаточно: yaml.v3 умеет преобразовывать numeric scalar в строковое поле. Узкий YAML-unmarshal типа версии должен проверить scalar tag `!!str` и точное значение до преобразования. Это проверка типа поля, не собственный YAML parser. Основной decode остаётся `yaml.Decoder` с `KnownFields(true)` и проверкой EOF второго документа.

Декодировать обычные Go-структуры, включая `layouts`; библиотечную ошибку циклического alias обернуть контекстом config, сохранив исходное сообщение. Не строить alias graph, не добавлять visited-stack для YAML.

Альтернативы: string без tag-check ошибочно принимает numeric 1; поддержка 1/2 нарушает требование; yaml.Node graph нужен только для отвергнутой циклической модели.

### D2. Небольшая явная схема

```yaml
version: "draft-01"

layouts:
  service: &service
    - for: ['package.go']
      types: [Service]
      vars: ['Err*']
      funcs: [New]
    - for: ['run.go']
      funcs: ['Service.Run', 'Service.run*']

rules:
  - for: ['internal/services/*', 'internal/jobs/*']
    exclude: ['generated/**']
    imports:
      allow: ['${root}/internal/dto', '${root}/internal/helpers']
      deny: ['${root}/internal/repos/**']
    layout: *service
```

- `Config`: string Version, `map[string][]Layout` Layouts, `[]Rule` Rules.
- `Rule`: nonempty `[]string` For, optional `[]string` Exclude, imports Filter, optional layout list.
- `Layout`: nonempty For, optional Exclude, либо optional child layout list, либо списки Types/Vars/Consts/Funcs.
- Поля declaration-политик только `types`, `vars`, `consts`, `funcs`; все — массивы. Это сохраняет существующее множественное написание ключей, но не старую семантику.
- Оmitted/null/empty declaration list запрещает всё. `["*"]` явно разрешает всё.
- Отсутствие layout отличается от `layout: []`: нет layout-проверки против области, в которой не разрешён ни один Go-файл.
- Узел-ветка не принимает declaration fields даже с пустым значением; узел-лист с одними for/exclude валиден и запрещает все декларации.
- `layouts` — только хранилище YAML-шаблонов; имя элемента не запускает автоматического применения. Alias разрешается самим YAML decoder.
- Неизвестные поля, duplicate YAML keys, scalar вместо for-массива, пустой for, некорректный glob и placeholders не в своих полях дают config error.

Альтернатива единая мегаструктура с произвольными полями на любом уровне возвращает неоднозначность и свободу, от которых отказываемся.

### D3. Сегментный glob без новых диалектов

Сохранить текущий посегментный helper с `path.Match` и рекурсивным отдельным `**`. Добавить exhaustive table tests и единую validation-функцию. Консервативные `GlobIntersects` helpers удалить после проверки ссылок: конфиг не отклоняется за гипотетическое пересечение.

`*` не пересекает `/`; `**` допускает ноль сегментов, поэтому `models/**` совпадает с `models`. Dot в `Service.Run` не разделитель пути; обычный `*` его покрывает.

For/exclude — относительные filesystem-пути с `/`, без абсолютных путей или `..`; для них backslash не используется как Windows separator. Import paths и имена деклараций не преобразуются через filesystem cleaning. Не добавлять brace expansion или Unix `[!...]`.

`${root}` подставлять в разобранные imports allow/deny, не во весь YAML-текст. Unknown `${...}`, `$module` и prefix-подстановки вне declaration-списков отклонять с адресом поля. Module path, как и сейчас, читается из корневого go.mod без загрузки пакетов.

### D4. Контекст применения вместо скрытого inheritance

Строить filesystem inventory с нормализованными относительными путями. Root Rule выбирает файл либо каталог; каталог задаёт область своего поддерева. Все исходники в области остаются кандидатами, пока не исключены.

Для каждого применения хранить:

- стабильный адрес исходного правила, например `rules[0].layout[1]`;
- выбранный anchor directory или конкретный file;
- базу относительных путей;
- цепочку родительских exclude с исходными базами;
- применимые imports-политики и конечные declaration-листы.

Верхний for сопоставляется от project root. For дочернего layout сопоставляется от выбранного каталога. Branch с layout выбирает только каталоги; leaf — только файлы. Multi-segment leaf `handlers/*.go` разрешён без обязательного отдельного узла handlers.

Exclude относительно нового выбранного каталога; для leaf/file selector — относительно родительского каталога файла. Поэтому `for: ["handlers/*.go"], exclude: ["generated.go"]` исключает generated.go внутри handlers. Parent exclude продолжает действовать с прежней базой; child не может его отменить.

Scope exclusions не глобальны: второй независимый Rule может выбрать тот же файл. Одно reuse layout в разных anchor directories не должно менять общую структуру шаблона.

Вне всех Rule областей исходники не проверяются. Это осознанное удаление старого глобального fs-coverage, а не обход closed layout.

### D5. Выбор всех правил и локальный fallback

На каждом уровне соседних Rule/Layout для конкретного проверяемого пути:

1. Построить подходящие применения, учитывая тип объекта, anchor и exclude.
2. Найти применения через обычные for-элементы, отличные от точного `*`.
3. Если такие есть, подавить только fallback-применения этого уровня; иначе использовать подходящие `*`.
4. Дедуплицировать одно правило с несколькими совпавшими элементами for и одним контекстом.
5. Проверить все оставшиеся различные политики независимо.

Смешанный `for: ["*", "package.go"]` разрешён: правило обычное для package.go, fallback для остальных подходящих путей. Оно не выполняется дважды.

Fallback не означает рекурсивный glob: он по-прежнему сопоставляет один сегмент, а выбранный каталог может раскрывать вложенный layout. Дочернее конкретное правило не подавляет родительскую fallback-ветку. Exclude применяется до определения fallback, поэтому исключённая конкретная политика не блокирует подходящий fallback.

Пересечения на существующих проверяемых файлах: один `rule-overlap` warning для файла/группы соседних политик с перечислением стабильных адресов. Обычная root→branch→leaf цепочка не является пересечением. Один шаблон в двух независимых Rule остаётся двумя политиками.

Для каждого нарушения сохранить адрес конкретной политики в существующем строковом поле `rule`. Не объединять allow-списки. Разрешение только в одном правиле недостаточно. Порядок YAML влияет на адрес/порядок описания, но не на множество разрешённых деклараций или импортов.

Альтернативы union/last-wins отвергнуты пользователем; жёсткий запрет пересечений тоже отвергнут.

### D6. Closed layout без обязательных файлов

Для каждой выбранной области с layout каждый не исключённый Go-файл должен достигать хотя бы одного разрешающего leaf. Разные применимые root policies проверяют покрытие независимо: разрешение одной не исправляет нарушение другой.

Не дошёл до leaf — `layout-unmatched` error с адресом policy. Отсутствующий разрешённый файл, пустая директория и дополнительные non-Go-файлы не ошибка. Отдельные directories, filenames, declaration-count и consolidation механики удаляются.

Имя пакета проверяется AST-операцией для выбранных файлов один раз, с сохранением исключений main/root package. Это существующая маленькая проверка, не новая система naming modes.

### D7. Единая AST-инвентаризация деклараций

После selection разобрать каждый выбранный файл один раз через `go/parser`, собрать AST и imports. Не объединять platform variants в типизируемый пакет. Распределить AST input между layout/package-name, declarations и imports без зависимостей сервисов друг на друга.

Все type specs относятся к types, включая aliases, interfaces и named scalars. Для vars/consts каждое имя ValueSpec отдельно. Interface method entries, struct fields и local declarations не проверять. `_` не получает неявного исключения: это имя разрешается обычными glob, если такой top-level declaration существует.

Обычные функции — Name; методы — `Receiver.Name` с использованием существующего ReceiverName helper. Режим value/pointer и generic arguments не влияют на имя. Наличие типа-владельца или верность receiver syntax сверх AST не проверяется.

Filename prefixes:

1. Взять basename без `.go`, оставить буквы и цифры, удалив `_`, `-` и прочие разделители.
2. Для первой буквы выбрать верхний/нижний регистр; для остальных — Go Unicode simple upper/lower варианты, цифры оставить.
3. Сформировать безопасные glob-классы, не regex; не добавлять trailing `*`.
4. Если первая позиция не буква или нормализованное имя пусто, при использовании prefix выдать `layout-prefix`, а не раскрыть его в пустую разрешающую строку.

Платформенные части filename вроде `_linux` специально не удаляются: это обычная часть нормализованного имени. Prefix — текстовая подстановка, не возврат отдельной семантики exported/unexported. Для публичных методов ASCII-пример — `Service.[A-Z]*`; `[A-Z]*` проверяет начало всей строки и может пропустить Service.private.

### D8. Source imports без изменения allow/deny defaults

Проверять ImportSpec каждого выбранного файла по top-level policy, распространяя её на выбранное поддерево. Файловый Rule не расширять до всех файлов его пакета. Вложенный layout не задаёт свою imports-политику; для иной политики используется отдельный Rule.

Сохранить `Filter`, list shortcut, deny-first и текущую эвристику standard library: нет точки в первом сегменте пути. Не вводить одновременно новый реестр stdlib. Остальные пакеты того же модуля не имеют исключения.

Удалить checkCalls, SSA, CHA, VTA, call diagnostics и `analyzeCalls`. Отсутствующая зависимость и неопределённые имена не ошибки линтера. Синтаксически невалидный выбранный файл — операционная ошибка. Excluded/unselected source не разбирается.

Все выбранные `.go`, кроме тестовых/скрытых, проверяются независимо от build tags; это меняет прежние build-environment AST границы осознанно и должно быть заметно в release notes.

### D9. Диагностика, CLI и docs

Сохранить существующий Report/Violation JSON shape и коды `0/1/2`. Новые checks: `rule-overlap` warning, `layout-unmatched` и `layout-prefix` error. Сохранить `package-dir-binding`, `import-denied`, `{type,var,const,func}-decl-denied`. Удалить старые fs-mode/fs-coverage/binding/filenames/scattered/receiver/type-signature/call checks.

Report сортируется существующим компаратором. Для одинаковых ошибок разных политик адрес правила включить в message, чтобы не зависеть от map iteration. Операционная ошибка даёт stderr вместо частичного JSON. Warning-only overlap даёт exit 0.

Удалить migrate dispatch, -output и migration notes. Документировать command-specific flags: lint — config/format, docs — config. Имена config discovery, output GOLANGARCH.md и его write mode сохраняются.

Templater ходит только по decoded config, без filesystem source scan; выводит относительные базы, абстрактные prefixes, deny-by-default и fallback. Inline/alias эквивалентны. Старые promises о calls/signatures/missing files не должны остаться в сгенерированном тексте.

### D10. Разумные уточнения для draft-01

Следующие детали конкретизируют обсуждение и явно приняты в плане как рабочие defaults: `exclude` для файла от его родителя; fallback локален; excluded-specific не блокирует fallback; вне Rule областей нет глобального coverage; null declaration list равно пустому; ключи остаются множественными; source parse не зависит от build environment.

Это не скрытая совместимость. Изменение любого из этих defaults перед apply требует обновить соответствующие delta specs и acceptance cases, а не оставлять решение на усмотрение реализации.

## Risks / Trade-offs

- [Политика imports больше не обнаруживает запрещённую реализацию интерфейса] → явно удалить обещания этой гарантии и добавить негативную регрессию об отсутствии call diagnostics.
- [Пересечения увеличивают число диагностик] → стабильные адреса, дедупликация одного применения и один warning на реальную overlap-группу.
- [Раскрытие одного reusable layout в разных базах смешивает state] → immutable decoded templates, отдельные runtime contexts и тест двух независимых каталогов.
- [yaml.v3 нестрого преобразует scalar types] → отдельный tag-check версии и негативные тесты numeric/bool/null.
- [Проверки всех platform files находят больше нарушений, чем прежняя сборка] → явная документация и cross-build fixtures.
- [Stdlib heuristic пропускает domainless project paths] → задокументировать существующую эвристику и проверить deny override; не расширять scope исправлением её в этом change.
- [Потеря старого global coverage оставляет невыбранные области без проверки] → примеры полного root layout и явное описание границ; не добавлять неоговорённый global switch.
- [Новое schema naming сбивает с legacy v1] → всегда писать `version: "draft-01"` и отвергать числовые и строковые 1/2.
- [Упрощение self-config случайно разрешает всё] → review сохранённых архитектурных намерений и mutation fixtures, а не один успешный self-lint.
- [Публикационное имя draft-01 не SemVer v1.0.0] → release notes не обещают стабильный SemVer/API; способ доставки публикуется отдельно после одобрения.

## Migration Plan

Совместимости и конвертера нет. Порядок переключения:

1. Реализовать новый parser/matcher/context engine и постоянные tests без второй legacy runtime-ветки.
2. Перевести declarations/imports/controller/CLI/docs и удалить старые runtime механизмы в том же change.
3. Вручную заменить собственный YAML на `"draft-01"`; переписать docs/examples, перегенерировать GOLANGARCH.md.
4. Удалить ненужные зависимости через tidy, прогнать приёмку и проверить diff на оставшиеся legacy promises.
5. Подготовить release notes с меткой draft-01, новым примером и явными потерями гарантий.
6. После отдельного разрешения пользователя опубликовать draft-01. До разрешения не создавать tag/release и ничего не push.

Rollback реализации — предыдущий согласованный commit/релиз вместе с его старым конфигом. Новый конфиг не должен автоматически переводиться назад; это не задача migrate. Не выполнять reset/откат пользовательских изменений.

## Acceptance Plan

### Матрица постоянных автоматических проверок

Тестовые проекты должны жить в `testdata` соответствующих пакетов либо создаваться через `t.TempDir`; исходные fixture `.go` держать в непроверяемых testdata либо как текст с последующей записью во временный модуль. Ни один тест не зависит от сетевого скачивания fixture-зависимостей.

| ID | Проверка | Ожидаемый результат |
| --- | --- | --- |
| V01 | `"draft-01"` против numeric 1/2, `"1"`, `"2"`, null, missing | Только строковый `"draft-01"` принимается; остальные config error/CLI 2 |
| V02 | Unknown old fields, duplicate keys, second YAML document | Строгий отказ, без миграции |
| V03 | Неверный/пустой/scalar for, invalid glob, absolute/parent path | Ошибка с адресом поля |
| V04 | Alias reuse и конечная вложенность | Эквивалент inline, разные базы независимы |
| V05 | Cyclic YAML alias | Нативная ошибка yaml.v3, без зависания/custom cycle engine |
| V06 | Empty rules и selector без совпадений | Пустой отчёт, exit 0 |
| G01 | `*`, `?`, ranges, `[^...]`, escaping | Go path.Match semantics |
| G02 | `**` zero/one/many segments, terminal models/** | Корневой models и потомки; `/*` только один уровень |
| G03 | `*.go` и `**` рядом с `*` | Первые два не fallback |
| S01 | Верхний for с несколькими путями и file-only rule | Каждый anchor независим; directory coverage не требуется |
| S02 | Directory-local exclude на двух anchors | Исключения не привязаны к project root |
| S03 | File-only и multi-segment leaf exclude | База — каталог конкретного файла |
| S04 | Parent exclusion и независимое второе правило | Parent context не восстанавливает исключённый файл; второе правило может его проверить |
| S05 | Единственная specific policy плюс star | Star не выполняется |
| S06 | Две ordinary policies, обе проходят | Один overlap warning группы, exit 0 |
| S07 | Две ordinary policies, одна нарушена | Обе проверены, warning + error, exit 1 |
| S08 | Несколько элементов одного for совпадают | Одно применение, без ложного warning |
| S09 | Несколько fallbacks и смешанный `["*", "package.go"]` | Без двойного запуска; overlap только между разными политиками |
| S10 | Excluded specific + fallback | Fallback работает |
| S11 | Nested star + concrete child | Родитель не отключается дочерним совпадением |
| S12 | Пересечение шаблонов без реального исходника | Нет config error и warning |
| L01 | Unexpected direct/nested Go-файл | Layout-unmatched |
| L02 | Разрешённый файл отсутствует; пустые каталоги/non-Go files | Нет missing-file/структурного нарушения |
| L03 | Missing layout / explicit [] / leaf без declaration fields | Imports-only / запрет source paths / запрет деклараций |
| L04 | Конечная branch→leaf композиция и reused template | Относительные пути верны, нет declaration inheritance |
| L05 | Wrong package name, main/root exemptions | Package-dir-binding только в нужных случаях |
| D01 | Missing/null/[]/["*"] для всех четырёх видов | Запрет/запрет/запрет/разрешение |
| D02 | Struct/interface/scalar/alias/generic type, grouped declarations | Единые types, каждое имя отдельно |
| D03 | Fields/interface entries/locals | Не учитываются как top-level declarations |
| D04 | Receiver value/pointer/generic и другая структура | Service.Run нормализуется; Repository.Run отличается |
| D05 | ASCII public-method glob против whole-string glob | Service.[A-Z]* не пропускает private method; [A-Z]* имеет обычную широкую семантику |
| D06 | Foo_bar.go, foo-bar.go, digits, Unicode letters, platform suffix | Документированная нормализация и регистр, без неявного trailing star |
| D07 | Prefix для пустого/непригодного stem | Layout-prefix, не разрешение всего |
| I01 | Imports list/mapping, missing allow, empty allow, deny priority | Сохранённые defaults |
| I02 | Standard-library default и explicit deny; domainless path | Сохранённая эвристика, deny сильнее |
| I03 | Module-relative `${root}` и старый `$module` | Корректная подстановка / config error |
| I04 | Alias/dot/blank imports и file-only selection | ImportSpec path, не расширение до всего пакета |
| I05 | Несколько imports policies | Разрешение требуется в каждой |
| I06 | Interface/function calls, builtins и отсутствующие зависимости | Нет call diagnostics, нет загрузки зависимостей |
| P01 | Type-invalid, но syntax-valid source | Архитектурная проверка работает |
| P02 | Selected syntax-invalid source | Операционная ошибка, exit 2 |
| P03 | Excluded/unselected syntax-invalid source | Не разбирается, не проваливает lint |
| P04 | Linux/windows/tagged files при разных GOOS/GOARCH | Одинаковые source-policy результаты |
| P05 | Built binary без go в PATH, GOPROXY=off | Lint не требует Go toolchain для проверки fixture |
| P06 | Один файл под несколькими правилами | Один AST parse; независимые проверки политик |
| C01 | Text/JSON, empty violations [], counts, sorted report | Golden fixtures, повторный запуск даёт тот же результат |
| C02 | Clean/warning-only/error/operational error | Коды 0/0/1/2 |
| C03 | Migrate, -output, legacy numeric config | Отказ 2, нет notes/выходного файла |
| T01 | Docs inline/alias, imports shortcuts | Эквивалентные инструкции |
| T02 | Docs с синтаксически повреждёнными исходниками | Генерация работает без source scan |
| T03 | Instructions по prefixes, excludes, fallback/overlap | Нет старых calls/signatures/missing-file обещаний |
| R01 | Self-config и реальные source mutations | Сохранённые import/layout/declaration намерения проверяются |
| R02 | Dependency/runtime cleanup | Нет packages/ssa/callgraph/signatures/migrations в production import graph |
| R03 | Release docs | Release и schema version draft-01, без compatibility promises |

### Интегральные gates приёмки

1. Все cases V01–R03 реализованы постоянными тестами/проверками; mapping case→test указан в итоговом отчёте. Спецификационные сценарии не выдаются за уже выполненные тесты.
2. `go test ./...`, `go test -race ./...`, `go vet ./...`, build, установленный проектный golangci-lint и self-lint завершаются успешно. Ограничения окружения явно отмечаются, а не называются успешным запуском.
3. Новый self-config сравнивается с baseline 351 строка. Рабочая цель плана — не более 175 содержательных строк без минификации и без замены нужных политик на allow-all; отдельно сообщить physical/nonblank строки и используемые anchors. Это критерий удобства этого репозитория, не обещание для невиденного 2000-строчного конфига.
4. Self-lint даёт ноль ошибок и неожиданных warnings; intentional overlap остаётся в fixtures, не в собственном конфиге.
5. Два запуска docs дают одинаковый файл; второй запуск не создаёт diff. README/docs и GOLANGARCH.md согласованы с новой схемой.
6. В production imports нет x/tools packages/ssa/callgraph. `go mod tidy` не оставляет лишних зависимостей. Нет самостоятельного cycle-check engine, compatibility parser или migrate.
7. Release notes draft-01 содержат breaking changes, `version: "draft-01"`, примеры и потери гарантий; публикация остаётся отдельным действием.
8. Delta specs валидны; до archive главные specs не подменяют фактическую старую реализацию. Синхронизация/архивация только после реализации и её приёмки.
