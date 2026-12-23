package webutil

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/manoelmarquesfor/flowtime/internal/errs"
)

const (
	jsonInvalido          string = "json inválido"
	corpoRequisicaoVazio  string = "corpo da requisição vazio"
	campoDesconhecidoJSON string = "campo desconhecido no json"
	tipoCampoInvalido     string = "tipo de campo inválido"
	corpoMuitoGrande      string = "corpo da requisição muito grande"
)

func DecodeJSON(body io.Reader, v any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(v); err != nil {
		return parseJSONError(v, err)
	}

	if decoder.Decode(&struct{}{}) != io.EOF {
		return errs.NewEntidadeError(jsonInvalido)
	}

	return nil
}

func jsonFieldName(value any, fieldName string) string {
	typeOf := reflect.TypeOf(value)

	if typeOf.Kind() == reflect.Pointer {
		typeOf = typeOf.Elem()
	}

	if typeOf.Kind() != reflect.Struct {
		return fieldName
	}

	field, ok := typeOf.FieldByName(fieldName)
	if !ok {
		return fieldName
	}

	tag := field.Tag.Get("json")
	if tag == "" {
		return fieldName
	}

	name := strings.Split(tag, ",")[0]
	if name == "" {
		return fieldName
	}

	return name
}

func parseJSONError(value any, err error) error {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		msg := fmt.Sprintf(
			"%s: campo '%s' tem tipo inválido, esperado '%s'",
			tipoCampoInvalido,
			jsonFieldName(value, typeErr.Field),
			typeErr.Type.String(),
		)

		return errs.NewEntidadeError(msg)
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return errs.NewEntidadeError(jsonInvalido)
	}

	if errors.Is(err, io.EOF) {
		return errs.NewEntidadeError(corpoRequisicaoVazio)
	}

	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return errs.NewEntidadeError(corpoMuitoGrande)
	}

	// encoding/json não exporta um tipo para campo desconhecido, só a mensagem.
	if campo, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		return errs.NewEntidadeError(fmt.Sprintf("%s: %s", campoDesconhecidoJSON, campo))
	}

	// Qualquer outro erro de decodificação (ex.: JSON truncado) é erro do cliente, não 500.
	return errs.NewEntidadeError(jsonInvalido)
}
