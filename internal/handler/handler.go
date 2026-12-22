package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/events"

	"github.com/fre5h/transliteration-go"

	"github.com/fre5h/transliteration-telegram-bot/internal/model"
)

type LambdaHandler struct {
	telegramClient TelegramClient
}

func NewLambdaHandler(telegramClient TelegramClient) *LambdaHandler {
	return &LambdaHandler{telegramClient: telegramClient}
}

func (h LambdaHandler) HandleLambdaRequest(request events.LambdaFunctionURLRequest) (events.LambdaFunctionURLResponse, error) {
	var update model.Update

	if err := json.Unmarshal([]byte(request.Body), &update); err != nil {
		return createLambdaResponse(http.StatusInternalServerError, "Error on unmarshal json")
	}

	if update.UpdateId == 0 {
		return createLambdaResponse(http.StatusBadRequest, "Update id of 0 indicates failure to parse incoming update")
	}

	if responseBody, err := h.telegramClient.SendTextMessageToChat(update.Message.Chat.Id, prepareResult(update.Message.Text)); err != nil {
		log.Printf("error %s from telegram, response body is %s", err.Error(), responseBody)

		return createLambdaResponse(http.StatusInternalServerError, "Error on request to Telegram")
	}

	return createLambdaResponse(http.StatusOK, "OK")
}

func createLambdaResponse(statusCode int, body string) (events.LambdaFunctionURLResponse, error) {
	return events.LambdaFunctionURLResponse{StatusCode: statusCode, Body: body}, nil
}

func prepareResult(text string) (result string) {
	switch text {
	case "":
		result = "🤔 Вибачайте, але я вмію транслітерувати лише текстові повідомлення"
	case "/start":
		result = "Просто напишіть мені текст на українській мові 🇺🇦 і у відповідь отримаєте транслітерований 🇬🇧 текст"
	default:
		result = transliteration.UkrToLat(text)
	}

	return result
}
