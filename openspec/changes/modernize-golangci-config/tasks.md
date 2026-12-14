# Tasks

Tooling migration и source cleanup без изменения runtime contracts;
`skip_specs: true`. Исторический аудит — audit.md, актуальные решения — design.md.

## 1. Согласованный конфиг

- [x] 1.1 Проверить config verify, 82 enabled/33 disabled по точным именам, отсутствие active deprecated, шесть revive disables, gosec low/low с G204/G304/G306 exclusions и четыре форматтера; сохранить baseline и проверить неизменность .golangarch.yml.

## 2. Source cleanup и регрессии

- [x] 2.1 Исправить package/exported documentation и проверить отсутствие revive/exported/package-comments и staticcheck/ST1000 в полном lint.
- [x] 2.2 Исправить shadowing, имена результатов, nested/control-flag helpers и fieldalignment без изменения YAML/JSON контрактов; добавить соответствующие regression tests и выполнить package tests/lint.
- [x] 2.3 Исправить TestMain exit/cleanup, сохранить тесты прав 0640/0644 и проверить CLI normal/race tests без новых suppression comments.

## 3. Проверка реально работающего config

- [x] 3.1 Добавить exact inventory manifests и bounded clean/negative fixtures errcheck/errorlint/govet/staticcheck/gosec, включая проверку согласованных security exclusions; verify runner не принимает loader/config errors за ожидаемые findings.
- [x] 3.2 Добавить exercising formatter equivalence/idempotence и rewrite-rule probes; проверить runner с закреплённым go run без глобальных инструментов.
- [x] 3.3 Подключить make lint-config и обычный lint, обновить developer docs и проверить документированные команды.

## 4. Сквозная приёмка

- [x] 4.1 Выполнить full make lint, normal/race/vet/build и normal tests под Go 1.25; получить zero source/config/architecture diagnostics и сохранить полные логи.
- [x] 4.2 Повторить lint/config gates, выполнить production+CLI coverage и проверить неизменные архитектурные правила, deterministic generated docs, отсутствие новых dependencies/Go-directive изменений; strict OpenSpec validation/git diff --check.
- [x] 4.3 Записать approved hashes, authorizations, smoke/coverage/gate результаты в acceptance.md; после успешных gates обновить связанную приёмку align-code-with-linters 5.2/5.4 и simplify-config-draft-01 10.2 без переписывания исторических результатов.

## Workflow follow-up

- Дополнительные отключения/подавления и поведенческие компромиссы — только после отдельного решения пользователя.
- Commit, push, release, spec sync и archive — только после отдельного запроса.
