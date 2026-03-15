package handler

import (
	"net/http"
	"strconv"

	"llm-dashboard/internal/model"
	"llm-dashboard/internal/service"
)

func parseConversationFilters(r *http.Request) (model.ConversationFilters, error) {
	from, to, err := service.ParseDateRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		return model.ConversationFilters{}, err
	}

	minMessages := 0
	if raw := r.URL.Query().Get("min_messages"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			return model.ConversationFilters{}, err
		}
		minMessages = value
	}

	return model.ConversationFilters{
		Query:       r.URL.Query().Get("q"),
		Platform:    r.URL.Query().Get("platform"),
		Model:       r.URL.Query().Get("model"),
		Role:        r.URL.Query().Get("role"),
		From:        from,
		To:          to,
		MinMessages: minMessages,
	}, nil
}
