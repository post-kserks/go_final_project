package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	limitStr := r.FormValue("limit")
	limit := 10
	if limitStr != "" {
		var err error
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			writeJSONError(w, "Неверное значение limit", http.StatusBadRequest)
			return
		}
	}

	tasks, err := db.Tasks(limit)
	if err != nil {
		writeJSONError(w, "Ошибка получения задач", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(TasksResp{Tasks: tasks})
}
