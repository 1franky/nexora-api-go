package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
)

type sampleRequest struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}

// oneMB se escribe a mano A PROPÓSITO: si la prueba usara maxBodyBytes, al
// cambiar el límite en el código la prueba cambiaría con él y nunca fallaría.
// El número que define el contrato vive en la prueba.
const oneMB = 1 << 20

// jsonOfSize arma un JSON válido de exactamente n bytes, para probar el LÍMITE
// y no un error de sintaxis.
func jsonOfSize(t *testing.T, n int) string {
	t.Helper()
	const prefix, suffix = `{"name":"`, `","amount":1}`
	body := prefix + strings.Repeat("a", n-len(prefix)-len(suffix)) + suffix
	if len(body) != n {
		t.Fatalf("jsonOfSize: len = %d, want %d", len(body), n)
	}
	return body
}

type failingReader struct {
	err error
}

func (f failingReader) Read([]byte) (int, error) {
	return 0, f.err
}

func TestDecodeJSON(t *testing.T) {
	tests := []struct {
		name string
		// wantDstLen: para el caso grande, comprobar el largo en vez de comparar
		// un string de 1 MB en el mensaje de error.
		wantDstLen int
		body       io.Reader
		wantDst    sampleRequest
		wantErr    bool
		wantStatus int
		wantMsg    string
		want500    bool
	}{
		{
			name:       "JSON valido",
			body:       strings.NewReader(`{"name":"Nomina","amount":2500}`),
			wantDst:    sampleRequest{Name: "Nomina", Amount: 2500},
			wantErr:    false,
			wantStatus: http.StatusOK,
		},
		{
			name:       "cuerpo vacio -> 400",
			body:       strings.NewReader(``),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud está vacío.",
		},
		{
			name:       "request body nil -> 400",
			body:       nil,
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud está vacío.",
		},
		{
			name:       "SyntaxError real (falta el :) -> 400",
			body:       strings.NewReader(`{"name" "Nomina"}`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud no es un JSON válido.",
		},
		{
			// Antes se llamaba "por sintaxis", pero cortar tras la coma da
			// io.ErrUnexpectedEOF, no *json.SyntaxError.
			name:       "JSON cortado tras una coma (ErrUnexpectedEOF) -> 400",
			body:       strings.NewReader(`{"name":"Nomina",`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud no es un JSON válido.",
		},
		{
			name:       "JSON cortado (ErrUnexpectedEOF) -> 400",
			body:       strings.NewReader(`{"name":"Nomina"`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud no es un JSON válido.",
		},
		{
			name:       "tipo incorrecto en campo -> 400",
			body:       strings.NewReader(`{"name":"Nomina","amount":"no-es-numero"}`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    `El campo "amount" tiene un tipo inválido.`,
		},
		{
			name:       "campo desconocido -> 400",
			body:       strings.NewReader(`{"name":"Nomina","amount":100,"extraField":true}`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    `El campo "extraField" no está permitido.`,
		},
		{
			name:       "arreglo en lugar de objeto -> 400",
			body:       strings.NewReader(`[1,2]`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud debe ser un objeto JSON.",
		},
		{
			name:       "string en lugar de objeto -> 400",
			body:       strings.NewReader(`"hola"`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud debe ser un objeto JSON.",
		},
		{
			name:       "exactamente 1 MB -> pasa (borde del limite)",
			body:       strings.NewReader(jsonOfSize(t, oneMB)),
			wantDstLen: oneMB - len(`{"name":"","amount":1}`),
		},
		{
			name:       "1 MB + 1 byte -> 400",
			body:       strings.NewReader(jsonOfSize(t, oneMB+1)),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud supera el tamaño máximo de 1 MB.",
		},
		{
			name:       "objeto valido seguido de mas de 1 MB -> 400 de tamaño",
			body:       strings.NewReader(`{"name":"a","amount":1}` + strings.Repeat(" ", oneMB)),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud supera el tamaño máximo de 1 MB.",
		},
		{
			name:       "mas de un objeto JSON -> 400",
			body:       strings.NewReader(`{"name":"Uno","amount":1}{"name":"Dos","amount":2}`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud debe contener un solo objeto JSON.",
		},
		{
			name:       "JSON valido seguido de basura -> 400",
			body:       strings.NewReader(`{"name":"Uno","amount":1} basura`),
			wantErr:    true,
			wantStatus: http.StatusBadRequest,
			wantMsg:    "El cuerpo de la solicitud debe contener un solo objeto JSON.",
		},
		{
			name:       "error inesperado de lectura -> no es 400, WriteError responde 500",
			body:       failingReader{err: errors.New("disk i/o timeout")},
			wantErr:    true,
			wantStatus: http.StatusInternalServerError,
			wantMsg:    genericInternalErrorMessage,
			want500:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/movements", tt.body)

			var gotDst sampleRequest
			err := DecodeJSON(rec, req, &gotDst)

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("DecodeJSON() unexpected error: %v", err)
				}
				if tt.wantDstLen > 0 {
					if len(gotDst.Name) != tt.wantDstLen {
						t.Errorf("len(gotDst.Name) = %d, want %d", len(gotDst.Name), tt.wantDstLen)
					}
					return
				}
				if gotDst != tt.wantDst {
					t.Errorf("gotDst = %+v, want %+v", gotDst, tt.wantDst)
				}
				return
			}

			if err == nil {
				t.Fatalf("DecodeJSON() error = nil, want non-nil")
			}

			if tt.want500 {
				if _, ok := apperr.Message(err); ok {
					t.Errorf("unexpected domain message for infra failure: %v", err)
				}
			}

			errRec := httptest.NewRecorder()
			WriteError(errRec, req, err)

			if errRec.Code != tt.wantStatus {
				t.Fatalf("WriteError status = %d, want %d (body: %s)", errRec.Code, tt.wantStatus, errRec.Body.String())
			}

			var apiErr APIError
			if unmarshalErr := json.Unmarshal(errRec.Body.Bytes(), &apiErr); unmarshalErr != nil {
				t.Fatalf("json.Unmarshal(ApiError) failed: %v", unmarshalErr)
			}

			if apiErr.Message != tt.wantMsg {
				t.Errorf("ApiError.Message = %q, want %q", apiErr.Message, tt.wantMsg)
			}
		})
	}
}
