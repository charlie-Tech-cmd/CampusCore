package tenant

import "context"

type contextKey struct{}

func WithInstitutionID(ctx context.Context, institutionID int64) context.Context {
	return context.WithValue(ctx, contextKey{}, institutionID)
}

func InstitutionID(ctx context.Context) (int64, bool) {
	institutionID, ok := ctx.Value(contextKey{}).(int64)
	return institutionID, ok && institutionID > 0
}
