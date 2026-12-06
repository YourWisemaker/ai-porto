package controllers

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/agents"
	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/services"
)

const maxMessageLength = 500

type ChatController struct {
	cv   func(ctx context.Context) (*services.CV, error)
	ask  func(ctx context.Context, cv *services.CV, question string) (string, error)
	save func(chat *models.Chat) error
}

func NewChatController() *ChatController {
	return &ChatController{cv: services.DefaultCVStore.Current, ask: askCVAgent, save: saveChat}
}

func (r *ChatController) Store(ctx http.Context) http.Response {
	question := strings.TrimSpace(ctx.Request().Input("message"))
	if question == "" || utf8.RuneCountInString(question) > maxMessageLength {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{
			"error": "message is required and must be at most 500 characters",
		})
	}

	cv, err := r.cv(ctx.Context())
	if err != nil {
		facades.Log().Error("chat: load CV failed: ", err)
		return ctx.Response().Json(http.StatusServiceUnavailable, http.Json{
			"error": "the CV is not set up yet",
		})
	}

	if agents.IsMetaProbe(question) {
		return r.reply(ctx, question, agents.Refusal(cv.Profile))
	}

	answer, err := r.ask(ctx.Context(), cv, question)
	if err != nil {
		facades.Log().Error("chat: ask failed: ", err)
		return ctx.Response().Json(http.StatusBadGateway, http.Json{
			"error": "the assistant is unavailable, try again shortly",
		})
	}

	return r.reply(ctx, question, answer)
}

// reply logs the exchange and returns the answer.
func (r *ChatController) reply(ctx http.Context, question, answer string) http.Response {
	// ponytail: a failed log write still returns the answer, the log is nice to have
	if err := r.save(&models.Chat{Question: question, Answer: answer, Ip: ctx.Request().Ip()}); err != nil {
		facades.Log().Error("chat: save failed: ", err)
	}

	return ctx.Response().Success().Json(http.Json{"answer": answer})
}

func askCVAgent(ctx context.Context, cv *services.CV, question string) (string, error) {
	conversation, err := facades.AI().WithContext(ctx).Agent(&agents.CVAgent{Profile: cv.Profile, Body: cv.Body})
	if err != nil {
		return "", err
	}

	response, err := conversation.Prompt(question)
	if err != nil {
		return "", err
	}

	return response.Text(), nil
}

func saveChat(chat *models.Chat) error {
	return facades.Orm().Query().Create(chat)
}
