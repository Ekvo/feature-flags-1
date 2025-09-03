package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/valyala/fasthttp"
	"mime"
	"sort"
	"strings"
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

// Message - contain key / value for response
type Message map[string]any

// create line to response format {key1:value2},{key2,value2}...
// sort.Strings make the string predictable
func (msg Message) String() string {
	lineMsg := make([]string, 0, len(msg))
	for k, v := range msg {
		lineMsg = append(lineMsg, fmt.Sprintf(`{%s:%v}`, k, v))
	}
	sort.Strings(lineMsg)
	return strings.Join(lineMsg, ",")
}
