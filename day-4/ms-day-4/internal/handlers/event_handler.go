package handlers

import (
	"fmt"
	"ms-day-4/internal/models"
	"ms-day-4/internal/shared"
	"net/http"

	"github.com/labstack/echo/v4"
)

const mimeEventStream = "text/event-stream"

type EventHandler struct {
	stream models.EventStream
}

func NewEventHandler(stream models.EventStream) *EventHandler {
	return &EventHandler{stream: stream}
}

func (h *EventHandler) StreamLoanEvents(c echo.Context) error {
	events, cancel := h.stream.Subscribe()
	defer cancel()

	ctx := c.Request().Context()
	w := c.Response()
	w.Header().Set(echo.HeaderContentType, mimeEventStream)
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	w.Flush() // header langsung dikirim : client tahu ia sudah tersambung
	shared.Log(ctx).Info("sse subscriber tersambung")

	for {
		select {
		case <-ctx.Done(): // client menutup koneksi
			shared.Log(ctx).Info("sse subscriber terputus")
			return nil
		case data := <-events:
			if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
				return nil // client sudah pergi
			}
			w.Flush() // tanpa Flush, event tertahan di buffer dan tidak sampai ke client
		}
	}
}
