package usercontext

import "context"

// Отдельный тип для ключей контекста этого пакета
type contextkey struct{}

// Возвращает новый контекст, содержащий userID
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, contextkey{}, userID)
}

// Ищет значение по тому же ключу, что в WithUserID, и проверяет тип значения
func UserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(contextkey{}).(string)
	return userID, ok
}
