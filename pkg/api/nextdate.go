package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, date string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("пустое правило повторения")
	}

	d, err := time.Parse(dateFormat, date)
	if err != nil {
		return "", errors.New("неверный формат даты")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("неверный формат правила повторения")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("неверный формат для правила 'd'")
		}

		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", errors.New("неверный интервал для правила 'd'")
		}

		if days < 1 || days > 400 {
			return "", errors.New("интервал должен быть от 1 до 400")
		}

		for {
			d = d.AddDate(0, 0, days)
			if d.After(now) {
				break
			}
		}

		return d.Format(dateFormat), nil

	case "y":
		for {
			d = d.AddDate(1, 0, 0)
			if d.After(now) {
				break
			}
		}
		return d.Format(dateFormat), nil

	case "w":
		if len(parts) != 2 {
			return "", errors.New("неверный формат для правила 'w'")
		}

		days, err := parseDays(parts[1], 1, 7)
		if err != nil {
			return "", errors.New("неверные дни недели для правила 'w'")
		}

		return nextWeekdayDate(d, now, days), nil

	case "m":
		if len(parts) < 2 {
			return "", errors.New("неверный формат для правила 'm'")
		}

		days, err := parseDays(parts[1], -2, 31)
		if err != nil {
			return "", errors.New("неверные дни месяца для правила 'm'")
		}

		var months []int
		if len(parts) > 2 {
			months, err = parseDays(parts[2], 1, 12)
			if err != nil {
				return "", errors.New("неверные месяцы для правила 'm'")
			}
		}

		return nextMonthDate(d, now, days, months), nil

	default:
		return "", errors.New("неподдерживаемый формат правила")
	}
}

func parseDays(s string, min, max int) ([]int, error) {
	parts := strings.Split(s, ",")
	var days []int

	for _, part := range parts {
		day, err := strconv.Atoi(part)
		if err != nil {
			return nil, err
		}

		if day < min || day > max {
			return nil, errors.New("значение вне диапазона")
		}

		days = append(days, day)
	}

	return days, nil
}

func nextWeekdayDate(start, now time.Time, days []int) string {
	current := start
	for !current.After(now) || !containsDay(current, days) {
		current = current.AddDate(0, 0, 1)
	}
	return current.Format(dateFormat)
}

func containsDay(t time.Time, days []int) bool {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	for _, day := range days {
		if day == weekday {
			return true
		}
	}
	return false
}

func nextMonthDate(start, now time.Time, days, months []int) string {
	current := start
	for {
		if current.After(now) && matchesMonthDay(current, days, months) {
			break
		}

		current = current.AddDate(0, 0, 1)

		if current.After(now.AddDate(10, 0, 0)) {
			break
		}
	}
	return current.Format(dateFormat)
}

func matchesMonthDay(t time.Time, days, months []int) bool {
	if len(months) > 0 {
		currentMonth := int(t.Month())
		found := false
		for _, month := range months {
			if month == currentMonth {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	currentDay := t.Day()
	for _, day := range days {
		if day == currentDay {
			return true
		}

		if day < 0 {
			lastDay := daysInMonth(t.Year(), t.Month())
			if day == -1 && currentDay == lastDay {
				return true
			}
			if day == -2 && currentDay == lastDay-1 {
				return true
			}
		}
	}

	return false
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, "Неверный формат даты для 'now'", http.StatusBadRequest)
			return
		}
	}

	result, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
