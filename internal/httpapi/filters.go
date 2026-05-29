package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"
)

type filters struct {
	Branch  string
	From    time.Time
	To      time.Time
	Module  string
	Package string
	Status  string
	Limit   int
	Offset  int
}

func parseFilters(r *http.Request, defaultBranch string) (filters, error) {
	now := time.Now().UTC()
	q := r.URL.Query()
	f := filters{
		Branch:  q.Get("branch"),
		From:    now.AddDate(0, 0, -30),
		To:      now,
		Module:  q.Get("module"),
		Package: q.Get("package"),
		Status:  q.Get("status"),
		Limit:   100,
	}
	if f.Branch == "" {
		f.Branch = defaultBranch
	}
	if value := q.Get("from"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return f, err
		}
		f.From = parsed
	}
	if value := q.Get("to"); value != "" {
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return f, err
		}
		f.To = parsed.Add(24*time.Hour - time.Nanosecond)
	}
	if value := q.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 500 {
			return f, errors.New("invalid limit")
		}
		f.Limit = limit
	}
	if value := q.Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)
		if err != nil || offset < 0 {
			return f, errors.New("invalid offset")
		}
		f.Offset = offset
	}
	return f, nil
}
