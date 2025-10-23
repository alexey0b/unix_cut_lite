# 🧘🏼‍♀️ Unix Cut Lite

Легковесная реализация утилиты `cut` на Go с поддержкой основных флагов Unix cut.

## ✅ Поддерживаемые флаги

| Флаг                    | Описание                           | Пример                                              |
| ----------------------- | ---------------------------------- | --------------------------------------------------- |
| `-f, --fields LIST`     | Выбрать поля из списка             | `echo "a,b,c,d" \| ./unix_cut_lite -f 1,3 -d ","` |
| `-d, --delimiter DELIM` | Использовать разделитель           | `echo "a:b:c" \| ./unix_cut_lite -f 2 -d ":"`      |
| `-s, --only-delimited`  | Пропускать строки без разделителя  | `echo -e "a,b\nno-delim" \| ./unix_cut_lite -f 1 -d "," -s` |

---

## ▶️ Использование

- **Клонируйте репозиторий:**

```bash
git clone https://github.com/alexey0b/unix_cut_lite
```

- **Соберите утилиту:**

```sh
make build
```

- **Посмотрите все доступные команды**

```bash
make help
```

---

## Примеры использования

### Извлечение одного поля

```bash
echo "apple,banana,cherry" | ./unix_cut_lite -f 2 -d ","
# Output:
# banana
```

### Извлечение нескольких полей

```bash
echo "a,b,c,d,e" | ./unix_cut_lite -f 1,3,5 -d ","
# Output:
# a,c,e
```

### Диапазон полей

```bash
echo "one,two,three,four,five" | ./unix_cut_lite -f 2-4 -d ","
# Output:
# two,three,four
```

### Открытый диапазон

```bash
echo "a,b,c,d,e" | ./unix_cut_lite -f 3- -d ","
# Output:
# c,d,e
```

### Диапазон с начала

```bash
echo "x,y,z,w" | ./unix_cut_lite -f -2 -d ","
# Output:
# x,y
```

### Табуляция как разделитель (по умолчанию)

```bash
echo -e "name\tage\tcity\nJohn\t25\tNY" | ./unix_cut_lite -f 1,3
# Output:
# name	city
# John	NY
```

### Пропуск строк без разделителя

```bash
echo -e "a,b,c\nno-delimiter\nx,y,z" | ./unix_cut_lite -f 1 -d "," -s
# Output:
# a
# x
```

### Работа с файлами

```bash
# Создать тестовый файл
echo -e "name,age,city\nAlice,30,Boston\nBob,25,NYC" > data.csv

# Извлечь имена и города
./unix_cut_lite -f 1,3 -d "," data.csv
# Output:
# name,city
# Alice,Boston
# Bob,NYC
```

---

## 🛠️ Технические ресурсы

### Требования

- Go 1.22+
- Unix/Linux/macOS

### Зависимости

- **[spf13/pflag](https://github.com/spf13/pflag)** - POSIX/GNU-style флаги
- **[stretchr/testify](https://github.com/stretchr/testify)** - Тестирование

---

## 📚 Полезные команды

```bash
# Посмотреть все доступные команды
make help

# Запустить тесты
make test

# Запустить линтер (должен быть установлен golangci-lint)
make lint

# Собрать бинарный файл
make build

# Запустить с примером
echo "a,b,c,d" | ./unix_cut_lite -f 2,4 -d ","
```

---

## 🧪 Тестирование

```bash
# Запустить все тесты
go test ./...

# Запустить тесты с покрытием
go test -cover ./...

# Запустить конкретный тест
go test -run TestCut/single ./internal/usecase
```

---

**Справочная информация:**
- [Официальная документация GNU cut](https://www.gnu.org/software/coreutils/manual/html_node/cut-invocation.html#cut-invocation)

---