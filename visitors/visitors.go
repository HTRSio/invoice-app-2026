// Package visitors tells apart the people who use the app without signing in.
package visitors

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const sessionKey = "visitor_id"

type contextKey struct{}

// A client without cookies, like most bots, is a new visitor on every request, and each one costs seven invoices.
var newVisitors = middleware.ThrottlePerHour(30).WithBucket("new-visitors")

// Identify finds the visitor that the session remembers, or welcomes a new one with sample invoices.
func Identify(r *web.Request, next web.Next) *web.Response {
	visitor, err := returning(r)
	if db.IsNotFound(err) {
		return newVisitors.Handle(r, func(r *web.Request) *web.Response {
			visitor, err := actions.CreateVisitor(r)
			if err != nil {
				return web.Fail(err)
			}
			r.Session().Put(sessionKey, visitor.ID)

			return serve(r, next, &visitor)
		})
	}
	if err != nil {
		return web.Fail(err)
	}

	return serve(r, next, &visitor)
}

// Current returns the visitor behind the request. It works only on routes that run Identify.
func Current(ctx context.Context) *models.Visitor {
	return ctx.Value(contextKey{}).(*models.Visitor)
}

func serve(r *web.Request, next web.Next, visitor *models.Visitor) *web.Response {
	return next(r.WithContext(context.WithValue(r.Context(), contextKey{}, visitor)))
}

func returning(r *web.Request) (models.Visitor, error) {
	visitor, err := model.Find[models.Visitor](r, r.Session().ValueOr[int64](sessionKey, 0))
	if err == nil {
		err = model.Update(r, &visitor, db.Values{"last_seen_at": date.Now(r)})
	}

	return visitor, err
}
