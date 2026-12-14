# Tasks

Подтверждённый контракт: imports — только список разрешённых glob-путей;
missing/blank/null/[] эквивалентны; stdlib всегда разрешена. Код пока не изменён.

## 1. Единая конфигурационная модель

- [x] 1.1 Заменить Rule.Imports/Filter на config.Patterns, удалить Allow/Deny/Matches и обновить все generic source-проекции; проверить сборкой и config-тестами принятие списка и missing/blank/null/[], отказ mappings allow/deny/{} и нестроковых элементов.
- [x] 1.2 Перевести glob-валидацию и ${root}-подстановку на непосредственный список, обновить docs/configuration.md; проверить config.Load tests для glob/root, пустых форм и ошибок с адресом rules[i].imports.

## 2. Закрытая import-политика

- [x] 2.1 Упростить imports.Run до stdlib-исключения и совпадения со списком, убрать unrestricted и deny-ветки; проверить controller-тестами fmt/os при всех пустых формах, отказ неуказанному example.com/driver и выборочное разрешение нестандартных пакетов.
- [x] 2.2 Заменить старые allow/deny/default tests новыми CLI/controller regression cases, обновить docs/imports.md; проверить alias/dot/blank imports, несколько независимых правил, source-only запуск без toolchain и независимость ast.depends без ослабления self-layout.

## 3. Инструкции и примеры

- [x] 3.1 Удалить unrestricted/deny-формулировки templater и оставить пустой/непустой список с безусловно разрешённой stdlib; проверить equivalent instructions для missing/blank/null/[] и отказ старым mappings в lint/docs.
- [x] 3.2 Исправить актуальные README/docs/examples и перегенерировать GOLANGARCH.md, сохранив пользовательское форматирование и self-rules; проверить examples parser tests и отсутствие обещаний allow/deny или запрета stdlib в актуальных инструкциях.

## 4. Приёмка

- [x] 4.1 Прогнать go test -count=1 ./..., go test -race -count=1 ./..., go vet ./... и build/CLI smoke tests; записать результат в acceptance.md, отделяя заранее существовавшие self-layout/golden проблемы от регрессий, не исправляя их ослаблением правил.
- [x] 4.2 Выполнить openspec validate imports-explicit-permission-list --strict и проверить diff на отсутствие unintended layout/AST изменений; записать итог и порядок синхронизации после двух предыдущих changes.

## Workflow follow-up

- Реализацию начать только по отдельному запросу пользователя после подготовки плана.
- Синхронизация, archive, commit, push и release не входят в эту задачу без отдельного запроса.
