# Исходный аудит конфигурации до согласования новой политики

Этот файл сохраняет исторические результаты первоначального исследования.
Последующие решения пользователя и актуальная реализация описаны в design.md
и acceptance.md; предложенный ниже минимальный кандидат не является итоговым
конфигом из 82 активных линтеров.

## Проверенная исходная точка

- Go module proxy `@latest`: golangci-lint **v2.16.0**, релиз 2026-12-09;
  tool module требует Go 1.26.0. Makefile уже закрепляет эту версию.
- `.golangci.yml` использует правильную схему `version: "2"` и проходит
  `golangci-lint config verify`. Это не сломанный или v1-конфиг.
- `linters --json`: **95 enabled**, 20 disabled. Форматтеры:
  gci, gofmt, gofumpt, goimports.
- Основной репозиторий проходит lint с 0 source issues, но со служебными
  deprecation warnings. Test/race/vet/build и Go 1.25 тесты уже проходят
  после align-code-with-linters.
- Исходный `.golangci.yml` SHA-256:
  `7da1252992f25065dde33ed23ead628e9723d36f6330567680035f903a59e1ac`.
- `.golangarch.yml` SHA-256:
  `7399a6f1d42d94486001f24ad230c6bf3ef763fa4b6123ac66e469a0918e4583`.

## Устаревшие настройки и неожиданные эффекты

1. **gofumpt.extra-rules** устарел, но ещё работает. В поставляемом gofumpt
   v0.12.0 он включает не два, а три extra rules: group-params,
   clothe-returns, balance-calls. Текст warning перечисляет только первые два;
   слепое копирование warning не является эквивалентной миграцией.
2. **gomodguard и gomodguard_v2** одновременно enabled из-за default all.
   Первый deprecated. Settings allowed/blocked/local-replace для обоих не заданы,
   то есть проектная политика ограничений модулей не настроена. Нельзя
   описывать сам факт включения как работающий allowlist зависимостей.
3. **exhaustruct** disabled, но **exhaustruct_v5** enabled. Это разные имена.
   При code cleanup новая проверка действительно находила пропущенные поля.
   План сохраняет фактическую проверку v5, а не угадывает историческое намерение.
4. **wsl** disabled и **wsl_v5** enabled — корректная действующая замена.
   При default all нельзя просто удалить legacy disable-имена: старые линтеры
   могут снова попасть в enabled и породить warnings/дублирование.
5. **default all** делает набор зависимым от версии инструмента. Сам по себе это
   не ошибка; pin v2.16.0 делает текущий запуск воспроизводимым. Переход на
   default none с явным enable-set — отдельная политика обновления, не
   обязательное условие устранения предупреждений.

## Включено, но это не означает защиту в текущем проекте

- **goheader**: нет template/template-path. Adapter v2.16.0 явно возвращает nil,
  не запуская проверку. Чтобы сделать его содержательным, сначала нужна
  согласованная политика copyright/license headers; её нельзя выдумать из воздуха.
- **importas**: отсутствуют alias rules и запреты дополнительных aliases.
  Проектная политика унификации import aliases не задана.
- **gomodguard_v2**: отсутствует dependency policy. Не добавлять автоматически
  allowlist по текущему go.mod или запрет replace: это новая политика.
- **sloglint/testifylint** настроены, но в production/test Go imports проекта
  сейчас нет log/slog и testify. Аналогично нет HTTP/SQL/Prometheus/OpenTelemetry
  integrations, к которым относилась бы часть library-specific линтеров.
  Отсутствие findings здесь не доказывает неисправность.
- **govet** отключает shadow/fieldalignment явно. Оба analyzer существуют в
  целевой версии. Считать fieldalignment «удалённым» и очищать настройку нельзя.
- **errorlint.asserts: false**, **perfsprint.strconcat: false** и выключенные
  revive rules — действующие явные ограничения, не нераспознанные параметры.
- **testpackage** по умолчанию допускает main и стандартные export_test.go /
  internal_test.go bridges. Это штатное поведение текущей конфигурации, не
  доказательство, что testpackage не запускался.
- **4 форматтера** частично перекрываются, но gofmt содержит явные rewrite-rules;
  удалять gofmt как «полный дубль gofumpt» без доказательства эквивалентности нельзя.

## Security audit — отдельно от миграции

`gosec.severity: high` вместе с `confidence: high` отфильтровывает не только шум,
но вообще все issues меньших уровней. Это валидная настройка, не schema error.
Исключения G404/G704 также действуют явно.

Read-only проба с severity medium / confidence medium, теми же G404/G704
исключениями и только gosec дала **27 findings**, exit 1:

- G304: 19 — file inclusion via variable.
- G204: 5 — subprocess/variable command arguments.
- G306: 3 — permissions шире 0600.

Часть — ожидаемые операции CLI с выбранными пользователем путями и тесты,
которые намеренно создают 0640/0644 для проверки formatter/docs permissions.
Это **не 27 подтверждённых уязвимостей**. Есть и production IO/exec sites,
поэтому при отдельном усилении нужна ручная triage, а не blanket exclusions
для tests или автоматическое разрешение всех таких операций.

Предложение отдельного follow-up: определить threat model локального CLI,
разобрать эти 27 мест, затем согласовать severity/confidence и G404/G704.
Нельзя менять threshold в технической миграции ради иллюзии нулевого результата.

## Проверенный минимальный кандидат

Во временном файле вне репозитория выполнены только:

- disable старого gomodguard;
- замена gofumpt.extra-rules тремя эквивалентными extra flags;
- остальные настройки сохранены, YAML только представлен компактнее.

Результат на текущем коде: schema verify — exit 0; полный lint —
**exit 0, `0 issues.`, без warnings/errors**.
Enabled set: **95 → 94**, удалён только gomodguard, добавлений нет.

Артефакты исследования:

- `/tmp/opencode/golangci-current-linters.json`
- `/tmp/opencode/golangci-modernized-probe.yml`
- `/tmp/opencode/golangci-modernized-linters.json`
- `/tmp/opencode/golangci-modernized-probe.log`
- `/tmp/opencode/golangci-security-audit.yml`
- `/tmp/opencode/golangci-security-audit.log`

Это sandbox-пробы, **не применение** нового конфига к репозиторию. Рабочие
`.golangci.yml`, `.golangarch.yml` и Go-код в ходе исследования не менялись.

## Источники

Проверены не только подсказки, но и исходники закреплённого релиза:

- [Reference config v2.16.0](https://github.com/golangci/golangci-lint/blob/v2.16.0/.golangci.reference.yml)
- [gofumpt adapter](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/goformatters/gofumpt/gofumpt.go)
- [gofumpt v0.12.0 Extra.Set](https://github.com/mvdan/gofumpt/blob/v0.12.0/format/format.go)
- [goheader no-template early return](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/golinters/goheader/goheader.go)
- [govet analyzers](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/golinters/govet/govet.go)
- [gomodguard/v2 adapter](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/golinters/gomodguard/gomodguard_v2.go)
- [gosec severity/confidence filter](https://github.com/golangci/golangci-lint/blob/v2.16.0/pkg/golinters/gosec/gosec.go)
