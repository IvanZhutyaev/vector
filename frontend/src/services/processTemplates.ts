// Minutes of human work per operation. Targets are hypotheses for a pilot.
export type Operation = { title: string; role: string; minutes: number }
export type Step = { source?: number; before: Operation; after: Operation }
export type Template = { title: string; document: string; steps: Step[] }

function step(source: number, title: string, role: string, minutes: number,
              next: string, owner: string, target: number): Step {
  return { source, before: { title, role, minutes }, after: { title: next, role: owner, minutes: target } }
}

export const templates: Record<string, Template> = {
  inventory: {
    title: 'Сверка складских остатков', document: 'Сверка остатков',
    steps: [
      step(1, 'Выгрузить остатки в Excel', 'Кладовщик', 1, 'Получить остатки из учётной системы', 'Интеграция', 0),
      step(2, 'Сверить артикулы и единицы', 'Кладовщик', 4, 'Проверить спорные совпадения', 'Кладовщик', 1),
      step(3, 'Найти причину расхождений', 'Кладовщик', 2, 'Разобрать отмеченные расхождения', 'Кладовщик', 1),
      step(4, 'Подтвердить корректировки', 'Старший смены', 1, 'Подтвердить корректировки', 'Старший смены', 1),
    ],
  },
  support: {
    title: 'Ответ на обращение', document: 'Обработка обращений',
    steps: [
      step(1, 'Определить тему обращения', 'Оператор', 1, 'Проверить выбранную тему', 'Оператор', 0.5),
      step(2, 'Найти правило в базе знаний', 'Оператор', 2.5, 'Проверить найденный источник', 'Оператор', 1),
      step(3, 'Написать ответ клиенту', 'Оператор', 2, 'Уточнить черновик ответа', 'Оператор', 1),
      step(4, 'Проверить и отправить', 'Оператор', 0.5, 'Подтвердить отправку', 'Оператор', 0.5),
    ],
  },
  documents: {
    title: 'Обработка счетов', document: 'Счета поставщиков',
    steps: [
      step(1, 'Открыть счёт и заказ', 'Бухгалтер', 1, 'Связать счёт с заказом', 'Интеграция', 0),
      step(2, 'Ввести реквизиты', 'Бухгалтер', 4, 'Проверить распознанные поля', 'Бухгалтер', 1),
      step(3, 'Сверить суммы', 'Бухгалтер', 2, 'Проверить расхождения', 'Бухгалтер', 2),
      step(4, 'Сохранить карточку', 'Бухгалтер', 1, 'Подтвердить запись', 'Бухгалтер', 1),
    ],
  },
  sales: {
    title: 'Распределение заявок', document: 'Распределение заявок',
    steps: [
      step(1, 'Перенести заявку в CRM', 'Менеджер', 2, 'Создать карточку из письма', 'Интеграция', 0),
      step(2, 'Проверить дубли', 'Менеджер', 1, 'Проверить совпадения', 'Менеджер', 1),
      step(3, 'Назначить ответственного', 'Менеджер', 1, 'Подтвердить назначение', 'Менеджер', 1),
    ],
  },
}

export function evidenceText({ before, after }: Step) {
  return `Замер на операцию. ${before.title} — ${before.role}, ${before.minutes} мин. Гипотеза пилота. ${after.title} — ${after.role}, ${after.minutes} мин.`
}
