package shorturl

import (
	"context"
	"time"
	"url-shortener/internal/errors"

	"github.com/gin-gonic/gin"
)

type Controller interface {
	RegisterRoutes(r *gin.Engine, fastLimit gin.HandlerFunc, strictLimit gin.HandlerFunc)
	Redirect(gctx *gin.Context)
	Shorten(gctx *gin.Context)
	Stats(gctx *gin.Context)
}

type Model interface {
	ResolveShortCode(ctx context.Context, code string) (string, errors.AppError)
	Shorten(ctx context.Context, originalURL string) (string, errors.AppError)
	GetClickCount(ctx context.Context, code string) (int, errors.AppError)
	GetUniqueVisitors(ctx context.Context, code string) (int, errors.AppError)
}

type Repository interface {
	GetURL(code string) (string, *time.Time, error)
	SaveURL(code string, originalURL string, expiresAt *time.Time) error
	RemoveURL(code string, userID string) error
	GetURLCached(ctx context.Context, code string) (string, error)
	SetURLCached(ctx context.Context, code string, url string) error
	IncrementClick(code string, timestamp time.Time, ip string) error
	GetClickCount(code string) (int, error)
	GetClickCountCached(ctx context.Context, code string) (int, error)
	SetClickCountCached(ctx context.Context, code string, count int) error
	GetUniqueVisitors(code string) (int, error)
	GetUniqueVisitorsCached(ctx context.Context, code string) (int, error)
	SetUniqueVisitorsCached(ctx context.Context, code string, count int) error
	TryOwnLink(userID string, code string) error
}
