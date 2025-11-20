package numbers

import (
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
)

type Handlers struct {
	numbersUseCase UseCases
	logger         *slog.Logger
}

func New(uc UseCases, logger *slog.Logger) *Handlers {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handlers{numbersUseCase: uc, logger: logger}
}

func (h *Handlers) AddNumberHandler(c *gin.Context) {
	var req addNumberReq

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("bad request body", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body, expected {\"value\":<int>}"})
		return
	}

	value := *req.Value

	ctx := c.Request.Context()

	if err := h.numbersUseCase.AddNumber(ctx, value); err != nil {
		h.logger.Error("failed to add number", "value", value, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to insert number"})
		return
	}

	numbers, err := h.numbersUseCase.GetNumbersSorted(ctx)
	if err != nil {
		h.logger.Error("failed to get numbers", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read numbers"})
		return
	}

	c.JSON(http.StatusOK, numbers)
}
