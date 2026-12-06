# PROGRESS: Go Backend (subtracker)

## Текущее состояние
- **Активный этап:** Этап 1 — Рождение `subtracker`
- **Активный модуль:** `02_collections_and_stats`
- **Текущий тикет:** `ticket_02` (Категории и группировка через мапы (`map`))
- **Статус:** Готово

## Что уже работает в `subtracker/`
- Инициализирован Go-модуль `subtracker` ([go.mod](file:///home/dima/Antigravity_projects/go_backend/subtracker/go.mod)).
- Консольный CLI-калькулятор в [main.go](file:///home/dima/Antigravity_projects/go_backend/subtracker/main.go), [subscription.go](file:///home/dima/Antigravity_projects/go_backend/subtracker/subscription.go) и [analytics.go](file:///home/dima/Antigravity_projects/go_backend/subtracker/analytics.go): ввод подписок с категориями, расчёт периодов, фильтрация (`getActiveSubs`, `getMinMonthlySubs`), максимум (`getMaxMonthlySub`), средний чек (`getAvgActiveMonthlyPrice`), группировка расходов по категориям в `map` с сортировкой ключей (`groupMonthlyPricesByCategory`, `printMonthlyPricesByCategory`) и сводные таблицы.

## Замечания с ревью / на доработке
- Нет.

## Слабые места (для повторения через `/quiz`)
- Поведение `break` внутри `switch` (или `select`), вложенного в цикл `for`: `break` прерывает ближайшую конструкцию (`switch`), а не внешний цикл.

## Журнал последних сессий
- Репозиторий пересобран под формат Project-First + Offer-First. Готовы к первому тикету.
- Завершён `ticket_01` (`01_cli_calculator`): проект инициализирован, табличный вывод и расчёт стоимости работают.
- Завершён `ticket_02` (`01_cli_calculator`): добавлены периоды оплаты, валидация и расчёт через `if`/`switch`.
- Завершён `ticket_03` и модуль `01_cli_calculator`: реализован интерактивный CLI-калькулятор в цикле `for` с итоговой сводкой.
- Завершён `ticket_01` (`02_collections_and_stats`): добавлена фильтрация слайсов, поиск максимума и расчёт среднего чека.
- Завершён `ticket_02` (`02_collections_and_stats`): добавлены категории подписок и отсортированный отчёт трат по категориям через `map`.