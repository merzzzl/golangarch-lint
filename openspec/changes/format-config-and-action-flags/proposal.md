# Proposal

## Why

Конфигу нужен детерминированный formatter без ручной правки стиля и с понятной инструкцией для ИИ. Сгенерированный GOLANGARCH.md должен быть самостоятельной документацией архитектурных правил, а CLI — позволять последовательно выполнить несколько действий одним запуском.

## What Changes

- **BREAKING**: заменить подкоманды флагами `--format`, `--docs`, `--lint`, комбинируемыми в одном запуске; порядок исполнения format → docs → lint.
- Использовать только двойной дефис, общий `--config`, необязательный root и `--help`. Без действия выводить help; при неверных аргументах — help с ошибкой.
- **BREAKING**: полностью удалить JSON-вывод и флаги выбора отчёта, включая --json. Lint всегда печатает текст.
- Formatter переписывает выбранный YAML: отступ 2 пробела; все строковые значения в одинарных кавычках; scalar arrays в flow-форме [], imports — блочный список. Структурные rules/ast/layout остаются блочными.
- Никогда не удалять и не добавлять конфигурационные ключи: missing остаётся missing, null остаётся null, все пустые массивы остаются []. Пустой imports тоже сохраняется как []; блочная форма применяется к непустому imports.
- Сохранять семантику, anchors/aliases/merge, пользовательские комментарии и порядок полей; не подставлять module path в исходный YAML.
- В начале YAML добавлять идемпотентный boilerplate: ИИ не редактирует файл без явного запроса пользователя, читает GOLANGARCH.md; указывается актуальная команда генерации через --docs.
- GOLANGARCH.md помечать DO NOT EDIT и давать команду регенерации. Вместо rules[i]/layout[i]/ast[i] использовать понятные заголовки пакетов, файлов, fallback и слоёв.
- В начале GOLANGARCH.md подробно описывать все правила валидации/форматирования и их взаимодействие, чтобы агенту не требовалось искать семантику в git или исходниках. Экранировать $ плейсхолдеров в обычном Markdown-тексте.

## Capabilities

### New Capabilities

- `config-formatting`: стили YAML, безопасная нормализация пустых значений, сохранение семантики и boilerplate.

### Modified Capabilities

- `cli`: action flags, композиция действий, help и удаление JSON.
- `instruction-generation`: защищённый от ручных правок, человекочитаемый и самодостаточный GOLANGARCH.md.

## Impact

CLI, общая discovery/read часть config, новый formatter на YAML nodes,
templater, тесты/goldens, README/docs/Makefile и generated GOLANGARCH.md.
Новых YAML-библиотек и новой schema version не требуется.

Зависит от `imports-explicit-permission-list`: formatter валидирует новую list-only
схему с закрытым default. Удаление полей не выполняется даже при эквивалентных
defaults; явные overrides YAML merge сохраняются. Порядок синхронизации: simplify-config-draft-01,
add-ast-layer-dependencies, imports-explicit-permission-list, затем этот change.
Текущие self-layout пользователя не ослабляются; код по ним отдельно не рефакторится.
