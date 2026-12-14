# Design

## Context

Мотивация — proposal.md. Контракт остаётся в
`openspec/specs/ast-dependencies/spec.md`, особенно immediate concrete targets,
partial knowledge, unresolved warnings и additive hints.

Наблюдения по текущей реализации:

- `calls.go` создаёт SSA всех загруженных пакетов, VTA graph и `flow`.
- `flowUnknown` для каждого `ssa.UnOp` повторно перебирает все `f.funcs`,
  blocks/instructions и `ssa.Store`; для полей сравнивает индекс поля и
  `types.Identical` типов базового значения.
- `flowResultUnknown` повторно ищет рёбра одного callsite и инструкции Return.
- `visiting` разрывает только текущую рекурсивную цепочку, но не сохраняет
  законченные результаты между запросами.

Evidence:

- Отменённый run:
  https://github.com/merzzzl/golangarch-lint/actions/runs/49397682851
  — make build 15с, ARCH step 12м36с до отмены. Это не время завершённого lint.
- Локальная 30-секундная выборка: `flowUnknown` flat 27.68с / 31.38с CPU,
  88.21%. Это профиль начального отрезка, не всего GitHub run.
- Временные диагностические файлы:
  `/tmp/opencode/arch-self-cpu.pprof`,
  `/tmp/opencode/arch-profile-probe.go`,
  `/tmp/opencode/arch-profile-overlay.json`,
  `/tmp/opencode/cancelled-arch-jobs.json`.
  Они не входят в репозиторий; будущая реализация должна уметь переснять профиль.
- Профилирование использовало внешний Go overlay, не меняло исходники/политику.

## Goals / Non-Goals

**Goals:**

- Подготовка данных один раз на snapshot; запросы читают относящиеся к ним
  записи и рёбра, а не весь SSA program.
- Повторные запросы и циклы не вызывают комбинаторный повтор обходов.
- Проверяемое ускорение на реальном self-lint и масштабируемых synthetic fixtures.

**Non-Goals:**

- Изменение SSA/VTA scope, reachable-only analysis, исключение stdlib/dependencies.
- Изменение правил, YAML/CLI, hints, ошибок и семантики warnings.
- Runtime depth/time cutoffs с признанием результата безопасным.
- Новые CLI-флаги профилирования, постоянный глобальный cache или новые permissions.
- Дополнительный CI-рефакторинг; объединённый workflow уже сделан отдельно.

## Decisions

### D1. Индексы SSA принадлежат одному анализу

Построить индекс Store один раз в подготовке `flow` после построения SSA.
Сохранять оба существующих вида соответствия: точный SSA address и поле
с равным field index / `types.Identical` типа базы. Нельзя заменять
`types.Identical` одним сравнением pointer identity типов: это может менять
соответствия aliases/generic instances.

Приватные модели и filename-bound helpers остаются в astcheck. Индексы не
выходят в config/models/helpers и не живут между lint invocations.

Альтернатива «кешировать только целый повторный вызов flowUnknown» оставляет
полный обход для каждого нового адреса и не решает масштабирование.

### D2. Циклы решаются как граф неизвестности

Отделить построение зависимостей SSA-значений от вычисления unknown.
Использовать монотонное распространение unknown по конечному графу (worklist
или SCC/fixed point), сохранив открытые входы и найденные concrete targets.
Завершённые результаты переиспользовать на snapshot. Не сохранять `false`,
полученный только из-за попадания в текущий recursion stack, как окончательный
безопасный результат.

Подготовить lookup для callsite targets и return values, если их повторные
сканирования сохранятся в профиле. VTA concrete graph остаётся источником
возможных целей; graph неизвестности не подменяет его всеми implementers.

### D3. Приёмка — скорость и семантика вместе

- Первоначально планировались полные before/after серии на обеих версиях Go.
  По отдельному решению пользователя дорогая старая серия остановлена:
  два завершённых Go 1.25 прогона и 30-секундный CPU-профиль достаточны как
  частичный baseline. Отменённые и отсутствующие прогоны не считаются успешными.
  Старая warm-медиана и полный end-to-end speedup не вычисляются.
- Сохранить имеющиеся toolchain/resource/cache metadata, commands, wall/CPU
  time, peak RSS, исходный полный отчёт из успешного lint и факт SIGTERM/143.
  Отдельно указать отсутствие старых Go 1.26 замеров и полного старого профиля.
- Для оптимизированной реализации сохранить полную серию: один cold и три warm
  self-lint runs на каждой поддерживаемой версии Go. Cold run использует
  отдельный пустой GOCACHE, не удаляет пользовательские caches.
- Критерии принятой пользователем сокращённой приёмки: warm median ≤10 секунд
  на фиксированной локальной reference machine, как минимум десятикратное
  ускорение повторных запросов в focused benchmark и структурная регрессия
  отсутствия полного SSA scan на каждый запрос. End-to-end замеры включают
  подготовку индексов, benchmark повторных запросов её не включает.
  Это не обещание десятикратного ускорения всего CLI и не SLA любой машины.
  Если цель не достигнута, задачу не закрывать молча: приложить профиль остатка
  и явно согласовать следующий шаг.
- Сравнить диагностики существующих вызовов до/после, допуская смещение номеров
  строк при рефакторинге. Новые callsites самой реализации проверить отдельно,
  не скрывать warnings и не вводить permissions ради зелёного отчёта.
- Добавить benchmark масштабирования по числу SSA-инструкций и повторных чтений;
  тестом/счётчиком подтвердить отсутствие полного program scan на каждом запросе.
  Не использовать хрупкий wall-time assert в обычных unit tests.

## Risks / Trade-offs

- [Index memory overhead] → замерять peak RSS/allocs, не дублировать SSA bodies,
  хранить ссылки и освобождать весь snapshot после Run.
- [Alias/field mismatch] → differential fixtures для одинаковых типов полей
  через aliases/generics и разных receiver types.
- [Cycle memoization hides unknown] → циклы с открытым входом, взаимная рекурсия,
  Phi mixtures и перестановки порядка запросов должны сохранять warnings/errors.
- [Fast but weaker analysis] → запрещены scope pruning и снятие AST; обязательны
  negative mutations, включая forbidden implementation через unassigned model.
- [Hardware noise] → одинаковые inputs/resources, repeated warm measurements,
  раздельные build/loading/SSA/VTA/flow timings.

## Migration Plan

После отдельного запроса пользователя реализация выполнена, normal/race/lint и
полные оптимизированные замеры собраны. Пользователь отдельно разрешил остановить
долгий старый baseline и скорректировать приёмку согласно D3, не ослабляя анализ.
Миграции конфига нет. Откат — только изменений реализации этой оптимизации,
без переписывания завершённых changes и без изменения политики.
