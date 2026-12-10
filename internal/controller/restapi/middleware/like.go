package middleware

import (
	"net/http"

	"github.com/evrone/go-clean-template/internal/usercontext"
	"github.com/gofiber/fiber/v3"
)

func Like(ctx fiber.Ctx) error {
	// Получаем и проверяем userID
	userID, ok := ctx.Locals("userID").(string)
	if !ok || userID == "" {
		return ctx.SendStatus(http.StatusUnauthorized)
	}

	// Создаем новый контекст и сохраняем его
	requestCtx := usercontext.WithUserID(ctx.Context(), userID)
	ctx.SetContext(requestCtx)

	return ctx.Next()
}
