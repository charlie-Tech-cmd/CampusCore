package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"campuscore/internal/models"
)

func parsePageRequest(r *http.Request) (models.PageRequest, error) {
	page := models.PageRequest{Limit: models.DefaultPageLimit}
	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil {
			return models.PageRequest{}, errors.New("limit must be an integer")
		}
		page.Limit = limit
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)
		if err != nil {
			return models.PageRequest{}, errors.New("offset must be an integer")
		}
		page.Offset = offset
	}
	if err := page.Validate(); err != nil {
		return models.PageRequest{}, err
	}
	return page, nil
}

func writePage[T any](w http.ResponseWriter, r *http.Request, page models.PageResult[T]) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Page-Limit", strconv.Itoa(page.Limit))
	w.Header().Set("X-Page-Offset", strconv.Itoa(page.Offset))
	w.Header().Set("X-Page-Has-More", strconv.FormatBool(page.HasMore))

	query := r.URL.Query()
	links := make([]string, 0, 2)
	if page.Offset > 0 {
		query.Set("offset", strconv.Itoa(max(0, page.Offset-page.Limit)))
		links = append(links, fmt.Sprintf("<%s>; rel=\"prev\"", pageURL(r.URL.Path, query)))
	}
	if page.HasMore {
		query.Set("offset", strconv.Itoa(page.Offset+page.Limit))
		links = append(links, fmt.Sprintf("<%s>; rel=\"next\"", pageURL(r.URL.Path, query)))
	}
	if len(links) > 0 {
		w.Header().Set("Link", strings.Join(links, ", "))
	}
	return json.NewEncoder(w).Encode(page.Items)
}

func pageURL(path string, query url.Values) string {
	return path + "?" + query.Encode()
}
