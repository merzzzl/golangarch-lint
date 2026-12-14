# Proposal

## Why

Текущее дерево содержит неактуальные названия и документацию, форматирование
скрыто в загрузчике конфигурации, а helper-пакет смешивает утилиты с доменными
правилами. Нужны понятные независимые команды, простой developer workflow и
самопроверка архитектурной цепочки CLI → controller → services.

## What Changes

- Переименовать `internal/dto` в `internal/models`, сервис `scope` в `selection`,
  DTO `Scope` в `SourceSet`; обновить вызовы, тесты, политики и документацию.
- Оставить helpers только для простых универсальных glob/string операций;
  перенести доменную логику к владельцам без межсервисных зависимостей.
- Выделить самостоятельные `Controller.Lint`, `Controller.Docs`,
  `Controller.Format` и чистый `Config.Format`, возвращающий `[]byte`. Удалить ветку FormatOnly из Load,
  сохранив module-free format и порядок format → docs → lint.
- По отдельному согласованию разрешить ровно `Config.Format`; остальные
  source permissions сохранить. Config загружает/валидирует/форматирует,
  controller оркестрирует действия и владеет atomic file output.
- Выполнять Load → Validate явно в main перед действиями. Validate проверяет
  только загруженную модель и возвращает error, не принимает YAML bytes.
  Controller.Format получает готовые config/document без скрытого Load.
- **BREAKING (presentation)**: больше не добавлять AI-баннер в YAML. Удалять
  только распознаваемый собственный блок, сохраняя пользовательские комментарии.
  CLI/schema/разрешения и generated Markdown DO NOT EDIT не меняются.
- Оставить только Make-команды build/install/test/lint. Test сразу собирает
  полное production+CLI coverage и запускает race; lint — один read-only вход.
- Заменить четыре прежних script/manifest файла двумя скриптами test.sh/lint.sh,
  без дублирующих списков линтеров; источники политики — `.golangci.yml` и pin.
- Перенести два маленьких CLI goldens из testdata в таблицу тестовых случаев,
  удалить папку без потери точных assertions.
- Перестроить docs по текущим полям: for/layout/imports/ast; удалить
  release-draft-01.md и устаревшие инструкции, актуализировать main specs.
  Исторические changes/acceptance и Git-историю не переписывать.
- Включить self AST только для cli/controller/services. Остальные пакеты
  ограничивать source imports, не назначая им AST-слоёв. Приёмка — 0 ошибок;
  unresolved warnings сохраняются видимыми, ноль warnings не требуется.
- Создать CI и оставить краткий README с ровно пятью бейджами: coverage,
  golangci CI, ARCH CI, GitHub Release, schema draft-01. Значения должны иметь
  реальные источники, без ручного процента покрытия или фиктивного pass.

## Capabilities

### New Capabilities

- `repository-quality`: четыре developer-команды, coverage, честные CI/status
  artifacts и ограниченная self AST-политика репозитория.

### Modified Capabilities

- `config-formatting`: banner-free format с сохранением YAML graph/IO-контракта.
  Capability уже введена завершённым format-config-and-action-flags; её дельта
  должна быть синхронизирована до применения текущего изменения.
- `instruction-generation`: справочник описывает текущий формат без обещания
  YAML-баннера и исторических инструкций.
- `configuration-migration`, `signatures`: retire устаревшие main capabilities
  через два removal-delta и retirement marker только текущего change.
  Пользователь отдельно разрешил sync этих двух дельт для baseline, без изменения
  исторических артефактов и без sync остальных дельт текущего change.

Внутренние переименования и Controller API — рефакторинг, не новые возможности
публичного CLI. Main specs пока отстают от завершённых changes: первым шагом
идёт их упорядоченная синхронизация, без archive или изменения истории.

## Impact

- internal/config, controller, models, helpers, services и CLI/tests.
- Makefile, scripts, docs, README, embedded/generated reference,
  `.golangarch.yml`, `.github/workflows` и актуальные main specs.
- Pin golangci-lint v2.16.0, согласованные 82 проверки и исключения не
  пересматриваются; Go directive и runtime dependencies не обновляются.
- Новый release, commit/push, переписывание истории и archive не входят в работу.
  Будущая CI-публикация coverage badge — отдельная явно описанная операция
  workflow на доверенных push в main, не публикация во время apply.
