package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"event-booking-system/internal/model"
)

func bindJSON(c *gin.Context, dst any) bool {
	if c.Request.Body == nil {
		c.JSON(http.StatusBadRequest, model.APIErrorResponse{
			Error: "request body cannot be empty",
		})
		return false
	}

	if err := c.ShouldBindJSON(dst); err != nil {
		c.JSON(http.StatusBadRequest, model.APIErrorResponse{
			Error:   "invalid request payload",
			Details: formatBindError(err),
		})
		return false
	}
	return true
}

func formatBindError(err error) string {
	if errors.Is(err, io.EOF) {
		return "request body cannot be empty"
	}
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return fmt.Sprintf("malformed JSON at byte offset %d", syntaxErr.Offset)
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return fmt.Sprintf("field %q expects type %s", typeErr.Field, typeErr.Type)
	}
	var valErrs validator.ValidationErrors
	if errors.As(err, &valErrs) {
		msgs := make([]string, 0, len(valErrs))
		for _, fe := range valErrs {
			msgs = append(msgs, fmt.Sprintf("field %q failed %s validation", fe.Field(), fe.Tag()))
		}
		return strings.Join(msgs, "; ")
	}
	return err.Error()
}

func parsePositiveID(c *gin.Context, param string) (int, bool) {
	raw := c.Param(param)
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, model.APIErrorResponse{
			Error:   "invalid path parameter",
			Details: fmt.Sprintf("%s must be a positive integer", param),
		})
		return 0, false
	}
	return id, true
}

func parsePaginationQuery(c *gin.Context) (model.PaginationParams, bool) {
	page := 1
	limit := 10

	if rawPage := c.Query("page"); rawPage != "" {
		p, err := strconv.Atoi(rawPage)
		if err != nil || p < 1 {
			c.JSON(http.StatusBadRequest, model.APIErrorResponse{
				Error:   "invalid query parameter",
				Details: "page must be an integer >= 1",
			})
			return model.PaginationParams{}, false
		}
		page = p
	}

	if rawLimit := c.Query("limit"); rawLimit != "" {
		l, err := strconv.Atoi(rawLimit)
		if err != nil || l < 1 {
			c.JSON(http.StatusBadRequest, model.APIErrorResponse{
				Error:   "invalid query parameter",
				Details: "limit must be an integer >= 1",
			})
			return model.PaginationParams{}, false
		}
		limit = l
	}

	return model.PaginationParams{Page: page, Limit: limit}, true
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		c.JSON(http.StatusNotFound, model.APIErrorResponse{Error: err.Error()})
	case errors.Is(err, model.ErrValidation), errors.Is(err, model.ErrInvalidReference):
		c.JSON(http.StatusBadRequest, model.APIErrorResponse{Error: err.Error()})
	case errors.Is(err, model.ErrConflict),
		errors.Is(err, model.ErrInsufficientTickets),
		errors.Is(err, model.ErrAlreadyCancelled),
		errors.Is(err, model.ErrEventNotBookable):
		c.JSON(http.StatusConflict, model.APIErrorResponse{Error: err.Error()})
	default:
		slog.Error("unhandled request error",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"error", err,
		)
		c.JSON(http.StatusInternalServerError, model.APIErrorResponse{
			Error: "internal server error",
		})
	}
}
