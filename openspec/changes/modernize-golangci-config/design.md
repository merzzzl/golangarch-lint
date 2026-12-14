# Design

## Context

Первоначальный аудит сохранён в audit.md как историческая исходная точка.
Последующее обсуждение и диагностические прогоны заменили первоначальный план
эквивалентной миграции 95→94 на осознанную политику из 82 активных линтеров.
Пользователь подтвердил выполнение до нулевого lint, включая source cleanup.

## Goals / Non-Goals

**Goals**

- Воспроизводимый warning-free конфиг, реально работающие анализаторы и нулевой
  полный lint, не только schema-valid YAML.
- Исправление документации, shadowing, результатов функций и структуры данных
  без изменения внешнего поведения.
- Smoke tests проверяют точный inventory, реальные diagnostics, исключения
  согласованных security rules и formatter equivalence/idempotence.

**Non-Goals**

- Новые отключения/подавления без отдельного согласования.
- Ослабление `.golangarch.yml`, тестов прав файлов или поддержки произвольного
  явно выбранного пользователем пути конфигурации.
- Изменение Go directive/dependencies, commit/push/release/sync/archive.

## Decisions

### D1. Согласованный inventory

`linters.default: all` с 33 явными disable-именами даёт ровно 82 активных линтера
на закреплённой v2.16.0. Список имён для регрессии берётся из фактически
согласованного профиля `/tmp/opencode/golangci-diagnostic-82.TaJKWu/linters.json`
и хранится в scripts manifest. Три legacy-имени exhaustruct/gomodguard/wsl
должны остаться disabled, иначе default all может их реактивировать.
При смене pinned версии проверяется inventory diff.

Все проверки предпочтительных revive/gocritic/staticcheck остаются включёнными,
кроме шести явно отклонённых revive rules. Govet включает все доступные на target
Go анализаторы. Существующие параметры остальных линтеров сохраняются.
Новых blanket test/file/package exclusions нет.

### D2. Security policy и осознанные границы

Gosec low/low сохраняется. Пользователь отдельно отклонил G306, G304 и G204:

- G306: fixtures с 0640/0644 нужны для проверки сохранения YAML permissions и
  нормализации docs permissions до 0600.
- G304: CLI намеренно читает явно выбранные пользователем файлы; остальные
  находки — чтение fixtures/goldens.
- G204: production go list и тестовые build/CLI запускаются через argv, не
  интерполяцией переменного текста в shell.

Эти ID отключены в config, а не спрятаны адресными комментариями.
Другие security rules активны; отсутствие findings не доказывает отсутствие
уязвимостей. Проверки конфигурации должны показывать и эти исключения.

### D3. Эквивалентное форматирование

gofumpt v0.12.0 ExtraRules=true включает три правила, несмотря на warning,
упоминающий только два: group-params, clothe-returns, balance-calls.
Все три явно включены вместо deprecated extra-rules. gci/gofmt/goimports и
gofmt rewrite-rules сохранены. Temp fixture упражняет все три extra rules;
старый и новый formatter profiles дают одинаковые байты, повторный новый
запуск идемпотентен.

### D4. Source cleanup без смены контрактов

- Добавить содержательные package/exported comments.
- Устранить shadowing локальными именами и явными именами результатов,
  не вводя неявные returns.
- Оптимизировать field alignment с keyed literals. Runtime formatter выдаёт
  yaml.Node, не marshal переставленной Go-структуры: регрессионные проверки
  фиксируют порядок и presentation graph исходного YAML.
- Разделить вложенные структуры на разрешённые архитектурой private types.
- listedPackage используется только для decode go list JSON. Имена тегов
  camelCase допустимы только с тестом декодирования реальных Go-ключей
  Dir/ImportPath/GoFiles/CgoFiles/Module/Path без потери данных.
- Изменить control-flag helpers на эквивалентные явно выраженные операции,
  сохранив round-trip всех YAML node kinds.
- TestMain выполняет cleanup/cancel перед os.Exit, сохраняя exit status.

`.golangarch.yml` остаётся побайтово неизменным. Не перемещать проверки в
неанализируемые wrappers ради обхода линтера. При новом конфликте поведения
остановиться и обсудить его, а не ослаблять тест.

### D5. Config smoke runner

Shell runner использует закреплённый go run, создаёт fixture-модули только в
собственном временном каталоге вне production inventory и не требует глобального
golangci-lint. Проверяет:

1. Schema, точные множества enabled/disabled, отсутствие active deprecated,
   прежние четыре форматтера и отсутствие config warnings.
2. Clean fixture → exit 0; negative cases errcheck/errorlint/govet/staticcheck/
   gosec → exit 1 и ожидаемый check ID. Loader/config failure не считается
   успешным negative test. Изоляция enable-only не заменяет полный project run.
3. Согласованные G204/G304/G306 не возвращаются; активный gosec check ловится
   даже при низкой severity. Исключения не означают пропуск всего gosec.
4. D3 formatter goldens, старые rewrite rules и идемпотентность.

Makefile `lint-config` запускает runner; обычный `lint` сохраняет build/vet/full
golangci и format/docs/architecture pipeline, добавляя config validation.
Docs описывают точные команды, новые settings и пересмотр inventory при upgrade.

### D6. Приёмка

Baseline до source cleanup: 174 findings; после авторизованного отключения трёх
gosec rules ожидаемо исчезают 27, остальные исправляются в source.
Полный lint, normal/race tests, vet, build, coverage и тесты на Go 1.25 должны
пройти. Повторный запуск deterministic, config warnings отсутствуют.

Записать новые hashes/логи и причины authorizations в acceptance.md, не менять
исторические результаты audit/align-code-with-linters. Связанные gates 5.2/5.4 и
simplify-config-draft-01 10.2 закрываются только после фактического полного
quality run, с указанием отдельно разрешённой новой конфигурации.

## Risks / Trade-offs

- [Config all расширяется при upgrade] → pin + exact inventory manifest.
- [Field reorder меняет marshaling] → проверить порядок, не принимать auto-fix
  без review; при конфликте запросить решение.
- [Security false positive замаскирован обходом API] → только явно согласованные
  ID exceptions; не делать синтаксические evasions.
- [Тесты стали зелёными за счёт ослабления] → сохранить permission/alias/order/
  external JSON contracts и полные normal/race/coverage runs.
- [Неверная приёмка старой политики] → исторические отчёты остаются неизменными,
  новые gates имеют новый approved config hash.

## Migration Plan

Обновить согласованный config; снять baseline; исправлять source по группам;
добавить smoke runner/docs; выполнить полную приёмку. Rollback касается только
собственных новых правок, не предыдущей незакоммиченной работы.
