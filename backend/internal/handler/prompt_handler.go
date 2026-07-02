package handler

import (
	"net/http"
	"strconv"

	"yulai-canvas/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type PromptHandler struct {
	svc *service.PromptService
}

func NewPromptHandler() *PromptHandler {
	return &PromptHandler{svc: service.NewPromptService()}
}

type APIResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func OK(data interface{}) APIResponse {
	return APIResponse{Code: 0, Msg: "ok", Data: data}
}

func Fail(msg string) APIResponse {
	return APIResponse{Code: -1, Msg: msg}
}

func (h *PromptHandler) List(c *gin.Context) {
	keyword := c.Query("keyword")
	tags := c.QueryArray("tag")
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Remove empty tags
	var filteredTags []string
	for _, t := range tags {
		if t != "" {
			filteredTags = append(filteredTags, t)
		}
	}

	result, err := h.svc.List(keyword, filteredTags, category, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Fail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, OK(result))
}
