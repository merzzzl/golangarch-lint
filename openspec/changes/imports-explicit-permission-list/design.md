# Design

## Context

Мотивация и окончательно подтверждённая семантика — в proposal и delta specs.
Уточнение пользователя: stdlib никогда не запрещается; отсутствие imports также
означает отсутствие разрешений на нестандартные импорты. Это исправляет прежние
planning artifacts, а не добавляет второй режим конфигурации.

Сейчас `Rule.Imports` — Filter с Allow/Deny; отсутствие Allow даёт unrestricted.
Filter.UnmarshalYAML принимает и список, и mapping. Config.Validate и Load
обходят оба поля; services/scope, layout, declarations и imports используют
generic-проекции config.Filter. Templater содержит отдельные ветки unrestricted,
empty allow и deny. Tests закрепляют старые mappings/defaults.

Основные specs — исторический baseline. Последовательность синхронизации:
simplify-config-draft-01 → add-ast-layer-dependencies → этот change.

## Goals / Non-Goals

**Goals**
- Один list-only тип и один закрытый default, без presence-флага/указателя.
- Сохранить строгий YAML, glob, root-подстановку и source-only pipeline.
- Удалить ошибочные обещания allow/deny из актуальных docs и generated инструкций.

**Non-Goals**
- Менять ast.depends, selector/layout семантику или переписывать source-структуру
  под текущие self-rules пользователя.
- Добавлять новую версию, миграцию либо разрешение запрещать stdlib.
- Перерабатывать существующий stdlib-классификатор: его domainless-эвристика
  остаётся отдельно документированным ограничением.

## Decisions

### D1. Заменить Filter единым Patterns

`Rule.Imports` становится Patterns. Его существующий strict decoder уже
принимает sequence string patterns и отклоняет mapping/non-string элементы.
Missing/null не требуют отдельного состояния: nil и empty одинаковы по len и
проверке разрешений. Проверить null на практике table-driven тестами.

Удалить Filter, его YAML decoder и Matches. Generic scope/selection-проекции
перевести на config.Patterns во всех source-сервисах. Config.Validate проверяет
непосредственно элементы Imports; Load подставляет root в них.

Альтернатива оставить Allow без Deny отклонена: лишний объект/указатель удерживает
несуществующее различие «списка нет» и «список пуст».

### D2. Единственный алгоритм source import-проверки

Сначала stdlib-исключение, затем совпадение хотя бы с одним перечисленным glob.
Нет совпадения — существующий import-denied с исходной позицией и адресом правила.
Не добавлять deny syntax, не интерпретировать glob как исключения. Все совпавшие
правила по-прежнему действуют независимо; ast не предоставляет imports-разрешений.

IsStdlibPackage не меняется в этом исправлении. Он эвристически считает пути без
точки в первом сегменте стандартными; нельзя выдавать это за точный inventory Go.
Новая схема не содержит способа обойти stdlib-исключение через deny.

### D3. Отразить новые defaults в инструкциях и тестах

Templater использует лишь пустой/непустой список, никогда не сообщает «разрешено
всё, если imports отсутствует». Обе ветки явно сохраняют stdlib-разрешение.
Заменить тесты эквивалентности mapping/list тестами missing/blank/null/[]; старые
mapping-примеры становятся отрицательными тестами parser/CLI lint/docs.

Обновить docs/imports, configuration, README и иные актуальные описания старых
defaults; GOLANGARCH перегенерировать, не менять вручную. Исторические предыдущие
change artifacts не переписывать: текущая поправка имеет приоритет после них.

## Risks / Trade-offs

- [Отсутствующее imports теперь запрещает внешние зависимости] → явные
  migration notes, regression cases и точечные разрешения в test fixtures.
- [Domainless путь похож на stdlib] → сохранить известное ограничение helper
  без скрытой package loading/зависимости от Go toolchain; точный classifier вне
  этого исправления.
- [Уже есть self-layout нарушения и устаревшие тестовые ожидания] → зафиксировать
  исходный результат, не ослаблять правила и не включать их рефакторинг в задачу.
- [Generic-проекции привязаны к Filter во многих сервисах] → обновить атомарно
  и проверить build/tests без изменений независимости сервисов.

## Migration Plan

Сначала заменить конфиг-модель и все её потребители с regression tests, затем
проверку и инструкции/docs. Не поддерживать mappings автоматически. Списки
сохраняют значение; пропущенное поле теперь закрыто. После проверки не выполнять
commit/push/archive/sync без отдельного запроса.
