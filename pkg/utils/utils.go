package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/valyala/fasthttp"
	"log"
	"mime"
)

var (
	// ErrUtilsInvalidMedia - неправильный тип media в запросе
	ErrUtilsInvalidMedia = errors.New("unexpected media type")

	// ErrUtilsEmptyBody - пустое тело в запросе, используется в 'DecodeJSON'
	ErrUtilsEmptyBody = errors.New("request body is empty")
)

// DecodeJSON - получение объекта 'obj' из запроса:
// проверка "Content-Type", тела ответа, запретить неизвестные поля 'DisallowUnknownFields'.
func DecodeJSON(req *fasthttp.Request, obj any) error {
	media := req.Header.Peek("Content-Type")
	parse, _, err := mime.ParseMediaType(string(media))
	if err != nil || parse != "application/json" {
		return ErrUtilsInvalidMedia
	}

	body := req.Body()
	if body == nil {
		return ErrUtilsEmptyBody
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	return dec.Decode(obj)
}

// формат логированя ошибки
func LogMessage(op string, message string) {
	log.Printf("path: {%s} error : {%s};\n", op, message)
}
