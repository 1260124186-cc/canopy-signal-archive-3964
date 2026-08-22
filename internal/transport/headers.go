package transport

import (
	"net/http"
	"strings"
	"sync/atomic"
)

type RequestID uint64

var nextID uint64

func NewRequestID() RequestID       { return RequestID(atomic.AddUint64(&nextID, 1)) }
func (id RequestID) String() string { return "req-" + itoa(uint64(id)) }
func itoa(value uint64) string {
	if value == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	for value > 0 {
		buf = append([]byte{byte('0' + value%10)}, buf...)
		value /= 10
	}
	return string(buf)
}
func EnsureRequestID(r *http.Request) string {
	if value := strings.TrimSpace(r.Header.Get("x-request-id")); value != "" {
		return value
	}
	value := NewRequestID().String()
	r.Header.Set("x-request-id", value)
	return value
}
func SetResponseID(w http.ResponseWriter, id string) { w.Header().Set("x-request-id", id) }
func IsValidID(value string) bool {
	return strings.HasPrefix(strings.TrimSpace(value), "req-") && len(strings.TrimSpace(value)) > 4
}
func Normalize(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func AddTraceHeader(w http.ResponseWriter, trace string) {
	if strings.TrimSpace(trace) != "" {
		w.Header().Set("x-trace", trace)
	}
}
func HeaderMap(r *http.Request) map[string]string {
	out := map[string]string{}
	for key, values := range r.Header {
		if len(values) > 0 {
			out[strings.ToLower(key)] = values[0]
		}
	}
	return out
}
func HasContentType(r *http.Request, want string) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("content-type")), want)
}
func Join(values ...string) string { return strings.Join(values, "/") }
