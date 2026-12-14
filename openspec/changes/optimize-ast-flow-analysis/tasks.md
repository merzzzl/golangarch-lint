# Tasks

Реализация начата по отдельному запросу пользователя после объединения CI.
Контракт — существующая `ast-dependencies`; критерии замеров — design.md, D3.

## 1. Воспроизводимый baseline и регрессии

- [x] 1.1 По отдельному решению пользователя остановить дорогую старую серию и сохранить частичный baseline: два завершённых Go 1.25 прогона, metadata/commands, wall/CPU/RSS, 30-секундный CPU sample, прежний полный отчёт и SIGTERM/143; явно указать неполноту старой серии, отсутствие старых Go 1.26 замеров и невозможность вычислить старую warm-медиану.
- [x] 1.2 Добавить focused fixtures для exact addresses, same-typed fields, aliases/generics и разных receiver types; проверить сохранение известных целей, open/partial warnings и запрета forbidden implementation за unassigned model через targeted AST/controller tests.
- [x] 1.3 Добавить benchmark повторных чтений при растущем SSA program и fixtures для Phi, взаимной рекурсии и циклов с открытым входом; проверить независимость результата от порядка запросов и сохранить исходные benchmark timings/allocs с командой воспроизведения.

## 2. Устранение повторного полного обхода

- [x] 2.1 Построить per-analysis Store indexes в приватном astcheck flow, сохранив exact-address и field/type соответствия; targeted regression tests и тестовый счётчик должны подтвердить один program scan при подготовке, а не новый scan на каждое чтение.
- [x] 2.2 Заменить повторную рекурсивную переоценку неизвестности на graph/worklist или SCC/fixed-point вычисление с переиспользованием завершённых результатов; проверить cycle/order/partial-target fixtures, не признавать recursion-stack false окончательной безопасностью.
- [x] 2.3 По повторному профилю устранить оставшиеся горячие повторные обходы callsite edges/return instructions, если они существенны; прогнать focused benchmarks и AST/hints/self-mutation tests, документировать фактическое устройство индексов и их lifetime в docs/architecture.md.

## 3. Интеграционная и performance-приёмка

- [x] 3.1 По согласованному D3 подтвердить полную cold/three-warm серию оптимизированного self-lint на Go 1.25/1.26, warm median ≤10с, ≥10× ускорение повторных запросов в focused benchmark, сохранение CPU/RSS/alloc measurements и отсутствие полного scan на каждый запрос; сопоставить с частичным baseline, не заявляя полную старую медиану или end-to-end speedup.
- [x] 3.2 Подтвердить семантическую эквивалентность отчётов существующих callsites, все negative mutations, visible warnings и ноль self-policy errors; выполнить make test на Go 1.25/1.26, полный make lint на Go 1.26 и git diff --check без новых ARCH/golangci permissions или потери assertions.
- [x] 3.3 Проверить отсутствие изменений CLI/YAML/API, основных specs и завершённых changes; выполнить openspec validate optimize-ast-flow-analysis --strict и оформить проверяемое заключение о скорости, корректности и памяти, не выдавая локальные замеры за успешный удалённый CI.

## Workflow follow-up

- Начать реализацию только по отдельному запросу пользователя.
- Commit, push, новый тег v0.1.0, sync specs и archive требуют отдельного запроса.
