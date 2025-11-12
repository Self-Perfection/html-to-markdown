# Анализ проблемы с обработкой whitespace в inline HTML элементах

## Краткое резюме

✅ **ПРОБЛЕМА УЖЕ РЕШЕНА в текущей версии библиотеки (V2)**

Библиотека **правильно** схлопывает последовательности whitespace (пробелы, табы, переносы строк) в один пробел внутри inline элементов согласно HTML/CSS стандарту.

---

## Описание проблемы (из issue)

**Проблема:** Библиотека сохраняет переносы строк внутри inline HTML элементов при конвертации в Markdown, что нарушает HTML/CSS стандарт whitespace обработки.

**Пример проблемного поведения:**

```html
<strong>000
    111
    222
</strong>
```

**Нежелательный результат (старое поведение):**
```markdown
**000
    111
    222**
```

**Ожидаемый результат:**
```markdown
**000 111 222**
```

---

## Результаты тестирования

### Текущая версия V2

Тесты показали, что библиотека **корректно** обрабатывает whitespace:

#### Test 1: `<strong>` элемент с переносами строк
```html
<strong>000
    111
    222
</strong>
```
**Результат:** `**000 111 222**` ✅

#### Test 2: `<a>` элемент с переносами строк
```html
<a href="https://example.com/">abc
    def
    hij</a>
```
**Результат:** `[abc def hij](https://example.com/)` ✅

#### Test 3: `<em>` элемент с переносами строк
```html
<em>italic
    text
    here</em>
```
**Результат:** `*italic text here*` ✅

#### Test 4: `<code>` элемент с переносами строк
```html
<code>code
    text
    here</code>
```
**Результат:** `` `code text here` `` ✅

### Вывод

Все inline элементы **правильно схлопывают** whitespace:
- Последовательности пробелов, табов и переносов строк → один пробел
- Поведение соответствует HTML стандарту (CSS `white-space: normal`)

---

## Технические детали

### Архитектура решения

Библиотека использует модуль `collapse` для обработки whitespace:

1. **`collapse/whitespace.go`** - функция `replaceAnyWhitespaceWithSpace()`
   - Схлопывает последовательности whitespace в один пробел
   - Оптимизирована для производительности (без аллокаций для строк без изменений)

2. **`collapse/collapse.go`** - функция `Collapse()`
   - Обходит DOM дерево
   - Применяет `replaceAnyWhitespaceWithSpace()` к текстовым узлам
   - Учитывает контекст (block/inline элементы, preformatted текст)

3. **`plugin/base/base.go`** - интеграция
   - Вызывает `Collapse()` на этапе `preRender`
   - Применяется ко всему документу перед конвертацией

### Логика обработки

```go
// Из collapse/whitespace.go:12
func replaceAnyWhitespaceWithSpace(source string) string {
    // Схлопывает [ \r\n\t]+ в один пробел
}
```

```go
// Из collapse/collapse.go:122
for node != element {
    if node.Type == html.TextNode {
        var text = replaceAnyWhitespaceWithSpace(node.Data)
        // ... обработка leading/trailing пробелов
    }
}
```

### Особенности обработки

✅ **Схлопывается whitespace для:**
- Inline элементы: `<strong>`, `<em>`, `<a>`, `<span>`, `<b>`, `<i>`, `<u>`, `<del>`, `<ins>` и др.
- Обычный текст внутри block элементов

❌ **НЕ схлопывается whitespace для:**
- `<pre>` - preformatted text (whitespace значим)
- `<code>` блоки внутри `<pre>` (inline `<code>` схлопывается)

---

## История проблемы

### Версия V2 (текущая)

- **Создана:** 31 августа 2024 года (коммит `0c652f3`)
- **Статус:** Функциональность `collapse` присутствует **с самого начала V2**
- **Результат:** ✅ Проблема решена

### Коммит от 4 ноября 2024 (`c37ad42`)

Улучшение: "connect collapse whitespace func to tag type map"
- Добавлен параметр `DomFuncs` для кастомизации
- Позволяет настраивать, какие узлы считать block/inline/preformatted
- Улучшена гибкость системы

### Версия V1 (старая)

- **Форк пользователя основан на:** коммит `830bf0a6f139` от 25 октября 2023
- **Возраст:** ~14 месяцев назад (на момент создания V2)
- **Вероятность проблемы:** В V1 возможно была проблема с whitespace

---

## Рекомендации для проекта Anytype

### Вариант 1: Обновление до V2 (РЕКОМЕНДУЕТСЯ)

**Преимущества:**
- ✅ Проблема с whitespace уже решена
- ✅ Улучшенная архитектура плагинов
- ✅ Активная разработка и поддержка
- ✅ Новые функции (table plugin, strikethrough, и др.)
- ✅ Лучшая производительность

**Что нужно сделать:**
1. Обновить зависимость с V1 на V2
   ```go
   // Старое
   github.com/anyproto/html-to-markdown

   // Новое
   github.com/JohannesKaufmann/html-to-markdown/v2
   ```

2. Обновить импорты
   ```go
   import htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
   ```

3. Адаптировать код к новому API V2
   - Основное отличие: использование плагинов
   - Более гибкая конфигурация

**Пример использования V2:**
```go
package main

import (
    "fmt"
    "log"

    htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
)

func main() {
    html := `<strong>000
        111
        222
    </strong>`

    md, err := htmltomarkdown.ConvertString(html)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(md)
    // Output: **000 111 222**
}
```

### Вариант 2: Портировать исправление в V1 (НЕ РЕКОМЕНДУЕТСЯ)

Если обновление до V2 невозможно:
1. Портировать код из `collapse/` директории V2 в V1
2. Интегрировать вызов `Collapse()` в pipeline конвертации
3. Добавить тесты

**Недостатки:**
- ❌ Требует значительных усилий на портирование
- ❌ Нужно поддерживать форк отдельно
- ❌ Не получите другие улучшения V2

---

## Тесты для проверки

См. `examples/whitespace_test/main.go` и `examples/whitespace_test/exact.go`

Запуск тестов:
```bash
cd examples/whitespace_test
go run main.go
go run exact.go
```

---

## Ссылки

- Upstream V2: https://github.com/JohannesKaufmann/html-to-markdown
- Ваш форк: https://github.com/Self-Perfection/html-to-markdown
- Anytype Heart: https://github.com/anyproto/anytype-heart
- HTML Whitespace spec: https://developer.mozilla.org/en-US/docs/Web/CSS/white-space

---

## Заключение

**Проблема, описанная в issue, УЖЕ РЕШЕНА в текущей версии библиотеки (V2).**

Библиотека корректно схлопывает whitespace внутри inline элементов согласно HTML/CSS стандарту.

**Рекомендация:** Обновить Anytype Heart с V1 на V2 библиотеки html-to-markdown.
