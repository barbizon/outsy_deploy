package model

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

type FilterBase struct {
	Page     *int
	PageSize *int
}

func (f *FilterBase) GetPage() int {
	if f.Page != nil && *f.Page > 0 {
		return *f.Page
	}
	return defaultPage
}

func (f *FilterBase) GetPageSize() int {
	if f.PageSize != nil && *f.PageSize > 0 && *f.PageSize <= maxPageSize {
		return *f.PageSize
	}
	return defaultPageSize
}

func (f *FilterBase) GetOffset() int {
	return (f.GetPage() - 1) * f.GetPageSize()
}

func (f *FilterBase) FromQuery(q map[string][]string) {
	if v, ok := q["page"]; ok && len(v) > 0 {
		if p, err := strconv.Atoi(v[0]); err == nil {
			f.Page = &p
		}
	}
	if v, ok := q["page_size"]; ok && len(v) > 0 {
		if ps, err := strconv.Atoi(v[0]); err == nil {
			f.PageSize = &ps
		}
	}
}

type PersonFilter struct {
	FilterBase
}

func NewPersonFilter(r *http.Request) PersonFilter {
	f := PersonFilter{}
	f.FromQuery(r.URL.Query())
	return f
}

type SignalHistoryFilter struct {
	FilterBase
	PersonID *uuid.UUID
	SpotID  *uuid.UUID
}

func NewSignalHistoryFilter(r *http.Request) SignalHistoryFilter {
	f := SignalHistoryFilter{}
	f.FromQuery(r.URL.Query())
	q := r.URL.Query()
	if v := q.Get("person_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.PersonID = &id
		}
	}
	if v := q.Get("spot_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.SpotID = &id
		}
	}
	return f
}

type RatingFilter struct {
	FilterBase
	PersonID *uuid.UUID
	SpotID  *uuid.UUID
}

func NewRatingFilter(r *http.Request) RatingFilter {
	f := RatingFilter{}
	f.FromQuery(r.URL.Query())
	q := r.URL.Query()
	if v := q.Get("person_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.PersonID = &id
		}
	}
	if v := q.Get("spot_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.SpotID = &id
		}
	}
	return f
}

type FavoriteFilter struct {
	FilterBase
	PersonID *uuid.UUID
}

func NewFavoriteFilter(r *http.Request) FavoriteFilter {
	f := FavoriteFilter{}
	f.FromQuery(r.URL.Query())
	return f
}
