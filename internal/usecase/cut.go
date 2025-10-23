package usecase

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unix_cut_lite/internal/domain"
)

// Cut реализует функциональность Unix команды cut для извлечения полей из текста
// Поддерживает одиночные поля (1), диапазоны (1-3), открытые диапазоны (2-, -3)
// и флаг OnlyDelimited для пропуска строк без разделителя
func Cut(input string, opts domain.CutOptions) (string, error) {
	// Разбиваем входной текст на строки и поля
	tbl := [][]string{}
	lines := strings.Split(input, "\n")
	maxFieldNum := 0
	for _, line := range lines {
		seq := strings.Split(line, string(opts.Delimiter))
		tbl = append(tbl, seq)
		maxFieldNum = max(maxFieldNum, len(seq))
	}

	// Парсим список полей в интервалы
	fieldsGroups := strings.Split(opts.FieldList, ",")
	intervals := [][2]int{}
	for _, group := range fieldsGroups {
		parsedGroup := strings.Split(group, "-")
		switch len(parsedGroup) {
		case 1:
			// Одиночное поле: "2" -> [2,2]
			start, err := strconv.Atoi(parsedGroup[0])
			if err != nil {
				return "", domain.ErrInvalidFieldRange
			}
			if start == 0 {
				return "", domain.ErrFieldNumIsZero
			}
			intervals = append(intervals, [2]int{start, start})
		case 2:
			// Диапазон полей: "2-4", "2-", "-4"
			if parsedGroup[0] == "" && parsedGroup[1] == "" {
				return "", domain.ErrInvalidFieldRange
			}

			start, err1 := strconv.Atoi(parsedGroup[0])
			end, err2 := strconv.Atoi(parsedGroup[1])
			switch {
			case err1 == nil && parsedGroup[1] == "":
				// Открытый диапазон: "2-" -> [2, maxFieldNum]
				intervals = append(intervals, [2]int{start, maxFieldNum})
			case parsedGroup[0] == "" && err2 == nil:
				// Диапазон с начала: "-3" -> [1, 3]
				intervals = append(intervals, [2]int{1, end})
			case err1 == nil && err2 == nil && start <= end:
				// Обычный диапазон: "2-4" -> [2, 4]
				intervals = append(intervals, [2]int{start, end})
			default:
				return "", domain.ErrInvalidFieldRange
			}
		default:
			return "", domain.ErrInvalidFieldRange
		}
	}

	mergedIntervals, err := mergeIntervals(intervals)
	if err != nil {
		return "", err
	}

	resultedLines := []string{}
	for _, line := range tbl {
		if opts.OnlyDelimited && len(line) < 2 {
			continue
		}
		if len(line) == 1 {
			if line[0] != "" {
				resultedLines = append(resultedLines, line[0])
			}
			continue
		}

		seq := []string{}
		for _, interval := range mergedIntervals {
			if len(line) < interval[0] {
				break
			}
			seq = append(seq, line[max(0, interval[0]-1):min(len(line), interval[1])]...)
		}
		resultedLines = append(resultedLines, strings.Join(seq, string(opts.Delimiter)))
	}

	return strings.Join(resultedLines, "\n"), nil
}

// mergeIntervals объединяет перекрывающиеся интервалы полей
// Например: [[1,3], [2,5], [7,9]] -> [[1,5], [7,9]]
func mergeIntervals(intervals [][2]int) ([][2]int, error) {
	if len(intervals) == 0 {
		return nil, fmt.Errorf("intervals are empty")
	}

	// Сортируем интервалы по началу, при равенстве - по концу
	sort.Slice(intervals, func(a, b int) bool {
		return (intervals[a][0] < intervals[b][0]) || ((intervals[a][0] == intervals[b][0]) && (intervals[a][1] < intervals[b][1]))
	})

	res := [][2]int{intervals[0]}
	for _, interval := range intervals[1:] {
		if res[len(res)-1][0] <= interval[0] && res[len(res)-1][1] >= interval[0]{
            res[len(res)-1][1] = max(res[len(res)-1][1], interval[1])
		}else {
            res = append(res, interval)
        }
	}

	return res, nil
}
