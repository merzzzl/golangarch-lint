# Proposal

## Why

Реализация ошибочно сохранила allow/deny mappings и разрешает любые зависимости при пропущенном imports. Пользователь подтвердил единую закрытую модель: imports содержит только разрешённые пути, а стандартная библиотека Go всегда разрешена.

## What Changes

- **BREAKING**: imports принимает только массив glob-строк, без mappings allow/deny и без совместимости с ними.
- Отсутствующий imports, пустое YAML-значение `imports:`, явный null и [] эквивалентны: запрещены все нестандартные импорты.
- Standard-library imports всегда разрешены, даже если список пуст или их нет в непустом списке; механизма их запрета нет.
- Удалить Filter.Allow/Filter.Deny, отдельную unrestricted-семантику и соответствующие ветки проверки, валидации, подстановок, инструкций и тестов.
- Сохранить glob-грамматику, `${root}`, source-only imports, пакетные selectors и независимость ast.depends.
- Версия остаётся исключительно строкой `"draft-01"`; миграций и публикации нет.

## Capabilities

### New Capabilities

Нет.

### Modified Capabilities

- `configuration`: единственная list-форма imports и одинаковые defaults missing/null/empty.
- `dependencies`: явные разрешения нестандартных source imports и безусловное stdlib-исключение без deny.
- `instruction-generation`: верные инструкции и эквивалентность пустых форм без обещания allow/deny.

## Impact

`internal/config`, generic scope/selection-проекции config.Filter, `internal/services/imports`, templater, controller/CLI/config tests, docs и generated GOLANGARCH.

Этот change применяется после `simplify-config-draft-01` и `add-ast-layer-dependencies`: старые planning artifacts содержат прежний, теперь явно исправленный контракт. Основные specs ещё не синхронизированы. Текущие пользовательские self-layout, их нарушения и связанные тесты не исправляются и не ослабляются в этой задаче.
