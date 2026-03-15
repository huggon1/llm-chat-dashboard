package service

import (
	"fmt"
	"strings"
	"time"

	"llm-dashboard/internal/model"
)

func buildConversationWhere(filters model.ConversationFilters, startAt int, includeRoleSearch bool) (string, []any, int) {
	return buildConversationWhereWithTimeColumn(filters, startAt, includeRoleSearch, "c.created_at")
}

func buildConversationWhereWithTimeColumn(filters model.ConversationFilters, startAt int, includeRoleSearch bool, timeColumn string) (string, []any, int) {
	clauses := []string{"1=1"}
	args := make([]any, 0, 8)
	idx := startAt

	add := func(clause string, value any) {
		clauses = append(clauses, fmt.Sprintf(clause, idx))
		args = append(args, value)
		idx++
	}

	if filters.Platform != "" {
		add("p.name = $%d", filters.Platform)
	}
	if filters.Model != "" {
		add("COALESCE(c.model_slug, '') = $%d", filters.Model)
	}
	if filters.From != nil {
		add(timeColumn+" >= $%d", *filters.From)
	}
	if filters.To != nil {
		add(timeColumn+" < $%d", *filters.To)
	}
	if filters.MinMessages > 0 {
		add("c.message_count >= $%d", filters.MinMessages)
	}
	if filters.Query != "" {
		pattern := "%" + filters.Query + "%"
		clauses = append(clauses, fmt.Sprintf("(c.title ILIKE $%d OR EXISTS (SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.content ILIKE $%d))", idx, idx))
		args = append(args, pattern)
		idx++
	}
	if includeRoleSearch && filters.Role != "" {
		add("EXISTS (SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.role = $%d)", filters.Role)
	}

	return strings.Join(clauses, " AND "), args, idx
}

func buildMessageWhere(filters model.ConversationFilters, startAt int) (string, []any, int) {
	clauses := []string{"1=1"}
	args := make([]any, 0, 8)
	idx := startAt

	add := func(clause string, value any) {
		clauses = append(clauses, fmt.Sprintf(clause, idx))
		args = append(args, value)
		idx++
	}

	if filters.Platform != "" {
		add("p.name = $%d", filters.Platform)
	}
	if filters.Model != "" {
		add("COALESCE(c.model_slug, '') = $%d", filters.Model)
	}
	if filters.From != nil {
		add("COALESCE(m.created_at, c.updated_at) >= $%d", *filters.From)
	}
	if filters.To != nil {
		add("COALESCE(m.created_at, c.updated_at) < $%d", *filters.To)
	}
	if filters.MinMessages > 0 {
		add("c.message_count >= $%d", filters.MinMessages)
	}
	if filters.Query != "" {
		pattern := "%" + filters.Query + "%"
		clauses = append(clauses, fmt.Sprintf("(c.title ILIKE $%d OR m.content ILIKE $%d)", idx, idx))
		args = append(args, pattern)
		idx++
	}
	if filters.Role != "" {
		add("m.role = $%d", filters.Role)
	}

	return strings.Join(clauses, " AND "), args, idx
}

func ParseDateRange(fromValue, toValue string) (*time.Time, *time.Time, error) {
	from, err := ParseDatePtr(fromValue)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid from: %w", err)
	}

	to, err := ParseDatePtr(toValue)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid to: %w", err)
	}
	if to != nil {
		exclusive := to.AddDate(0, 0, 1)
		to = &exclusive
	}

	return from, to, nil
}

func ParseDatePtr(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
