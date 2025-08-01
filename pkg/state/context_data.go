package state

import (
	"context"
)

// key is a non-exportable type, used to avoid key name collisions
type key int

// requestKey is the key to store RequestInfo in context
const requestKey key = 0

// RequestInfo holds contextual information for a request.
type RequestInfo struct {
	RequestID        string
	RequestKey       string
	RequestPath      string
	Language         string
	Timezone         string
	Timestamp        int64
	Version          string
	ServiceName      string
	UserID           string
	UserType         string
	SessionID        string
	AvailableSearch  []string
	AvailableOrderBy []string
}

// NewContext adds RequestInfo to the context.
func NewContext(ctx context.Context, info *RequestInfo) context.Context {
	return context.WithValue(ctx, requestKey, info)
}

// GetRequestInfo extracts RequestInfo from the context.
func GetRequestInfo(ctx context.Context) *RequestInfo {
	val, ok := ctx.Value(requestKey).(*RequestInfo)
	if !ok {
		// Return an empty value instead of nil to avoid panic
		return &RequestInfo{}
	}
	return val
}

// This function is used to add information to the context in each handler.

func (r *RequestInfo) SetUserID(userID string) *RequestInfo {
	r.UserID = userID
	return r
}

func (r *RequestInfo) SetUserType(userType string) *RequestInfo {
	r.UserType = userType
	return r
}

func (r *RequestInfo) SetSessionID(sessionID string) *RequestInfo {
	r.SessionID = sessionID
	return r
}

func (r *RequestInfo) SetServiceName(serviceName string) *RequestInfo {
	r.ServiceName = serviceName
	return r
}

func (r *RequestInfo) SetTimestamp(timestamp int64) *RequestInfo {
	r.Timestamp = timestamp
	return r
}

func (r *RequestInfo) SetAvailableSearch(fields []string) *RequestInfo {
	r.AvailableSearch = fields
	return r
}

func (r *RequestInfo) SetAvailableOrderBy(fields []string) *RequestInfo {
	r.AvailableOrderBy = fields
	return r
}
