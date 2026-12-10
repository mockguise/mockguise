package response_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/response"
)

const (
	mimeJSON  = "application/json"
	helloPath = "/hello"
)

func TestStaticBuilderDefaultsAndHeaders(t *testing.T) {
	t.Parallel()

	builder := response.NewStaticBuilder()
	req := core.IncomingRequest{Method: http.MethodGet, Path: helloPath}
	srcHeaders := map[string]string{"Content-Type": mimeJSON}
	def := core.ResponseDefinition{
		Headers: srcHeaders,
		Body:    `{"ok":true}`,
	}

	res, err := builder.Build(context.Background(), req, def)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Status)
	}
	if string(res.Body) != `{"ok":true}` {
		t.Fatalf("expected body %q, got %q", `{"ok":true}`, string(res.Body))
	}
	if res.Headers["Content-Type"] != mimeJSON {
		t.Fatalf("expected header copied, got %v", res.Headers)
	}

	res.Headers["Content-Type"] = "text/plain"
	if srcHeaders["Content-Type"] != mimeJSON {
		t.Fatalf("expected source headers not to be mutated")
	}
}

func TestStaticBuilderExplicitStatusAndBase64(t *testing.T) {
	t.Parallel()

	builder := response.NewStaticBuilder()
	req := core.IncomingRequest{Method: http.MethodGet, Path: helloPath}

	t.Run("preserves explicit status", func(t *testing.T) {
		t.Parallel()
		res, err := builder.Build(context.Background(), req, core.ResponseDefinition{
			Status: http.StatusCreated,
			Body:   "created",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != http.StatusCreated {
			t.Fatalf("expected status 201, got %d", res.Status)
		}
	})

	t.Run("decodes base64 body", func(t *testing.T) {
		t.Parallel()
		raw := []byte{0x00, 0x01, 0xfe, 0xff}
		res, err := builder.Build(context.Background(), req, core.ResponseDefinition{
			Status:     http.StatusOK,
			BodyBase64: base64.StdEncoding.EncodeToString(raw),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !bytes.Equal(res.Body, raw) {
			t.Fatalf("expected %v, got %v", raw, res.Body)
		}
	})
}

func TestStaticBuilderErrors(t *testing.T) {
	t.Parallel()

	builder := response.NewStaticBuilder()
	req := core.IncomingRequest{Method: http.MethodGet, Path: helloPath}

	t.Run("rejects invalid base64", func(t *testing.T) {
		t.Parallel()
		_, err := builder.Build(context.Background(), req, core.ResponseDefinition{
			BodyBase64: "!!!not-base64!!!",
		})
		if !errors.Is(err, core.ErrInvalidStub) {
			t.Fatalf("expected ErrInvalidStub, got %v", err)
		}
	})

	t.Run("rejects both body and bodyBase64", func(t *testing.T) {
		t.Parallel()
		_, err := builder.Build(context.Background(), req, core.ResponseDefinition{
			Body:       "hello",
			BodyBase64: base64.StdEncoding.EncodeToString([]byte("hello")),
		})
		if !errors.Is(err, core.ErrInvalidStub) {
			t.Fatalf("expected ErrInvalidStub, got %v", err)
		}
	})

	t.Run("respects cancelled context", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := builder.Build(ctx, req, core.ResponseDefinition{})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}
