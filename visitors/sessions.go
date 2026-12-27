package visitors

import (
	"context"

	"go.laravel.com/session"
)

// AnonymousSessions keeps sessions in the database, but leaves out the visitor's IP address and browser. The app never
// reads them.
type AnonymousSessions struct {
	*session.DatabaseStore
}

func (s AnonymousSessions) Write(ctx context.Context, id string, payload []byte, write session.Write) error {
	write.IP, write.UserAgent = "", ""

	return s.DatabaseStore.Write(ctx, id, payload, write)
}
