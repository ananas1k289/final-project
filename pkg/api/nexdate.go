package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("правило повторения не указано")
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная дата: %v", err)
	}

	parts := strings.SplitN(repeat, " ", 2)
	rule := parts[0]

	switch rule {
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if date.After(now) {
				break
			}
		}

	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("не указан интервал для правила d")
		}
		interval, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || interval <= 0 {
			return "", fmt.Errorf("некорректный интервал: %v", parts[1])
		}
		if interval > 400 {
			return "", fmt.Errorf("интервал превышает максимально допустимый (400)")
		}
		for {
			date = date.AddDate(0, 0, interval)
			if date.After(now) {
				break
			}
		}

	case "w":
		if len(parts) < 2 {
			return "", fmt.Errorf("не указаны дни недели для правила w")
		}
		days, err := parseInts(parts[1], 1, 7)
		if err != nil {
			return "", fmt.Errorf("некорректные дни недели: %v", err)
		}
		daySet := make(map[int]bool)
		for _, d := range days {
			daySet[d] = true
		}
		for {
			date = date.AddDate(0, 0, 1)
			wd := int(date.Weekday())
			if wd == 0 {
				wd = 7 // воскресенье = 7
			}
			if date.After(now) && daySet[wd] {
				break
			}
		}

	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("не указаны дни месяца для правила m")
		}
		monthParts := strings.SplitN(strings.TrimSpace(parts[1]), " ", 2)

		mdays, err := parseInts(monthParts[0], -2, 31)
		if err != nil {
			return "", fmt.Errorf("некорректные дни месяца: %v", err)
		}
		for _, d := range mdays {
			if d == 0 {
				return "", fmt.Errorf("недопустимый день месяца: 0")
			}
		}

		var months map[int]bool
		if len(monthParts) == 2 {
			ms, err := parseInts(monthParts[1], 1, 12)
			if err != nil {
				return "", fmt.Errorf("некорректные месяцы: %v", err)
			}
			months = make(map[int]bool)
			for _, m := range ms {
				months[m] = true
			}
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !date.After(now) {
				continue
			}
			if months != nil && !months[int(date.Month())] {
				continue
			}
			last := lastDay(date)
			secondLast := last - 1
			matched := false
			for _, d := range mdays {
				if d > 0 && d == date.Day() {
					matched = true
					break
				}
				if d == -1 && date.Day() == last {
					matched = true
					break
				}
				if d == -2 && date.Day() == secondLast {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}

	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: %s", repeat)
	}

	return date.Format(DateFormat), nil
}

func lastDay(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
}

func parseInts(s string, min, max int) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("не число: %s", p)
		}
		if n < min || n > max {
			return nil, fmt.Errorf("значение %d вне допустимого диапазона [%d, %d]", n, min, max)
		}
		result = append(result, n)
	}
	return result, nil
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "некорректный параметр now", http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err = w.Write([]byte(next)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
