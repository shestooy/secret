package middlewares

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

type logEntry struct {
	Time     string `json:"time"`
	RemoteIP string `json:"remote_ip"`
	Host     string `json:"host"`
	Method   string `json:"method"`
	URI      string `json:"uri"`
	Status   int    `json:"status"`
	Error    string `json:"error,omitempty"`
	Latency  string `json:"latency_human"`
	BytesIn  int64  `json:"bytes_in"`
	BytesOut int64  `json:"bytes_out"`
}

type statusRecorder struct {
	http.ResponseWriter
	Status int
	Size   int64
}

func (r *statusRecorder) WriteHeader(status int) {
	if r.Status == 200 {
		r.Status = status
		r.ResponseWriter.WriteHeader(status)
	}
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.Size += int64(n)
	return n, err
}

func LoggingMiddleware(logger *zap.SugaredLogger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{
				ResponseWriter: w,
				Status:         http.StatusOK,
			}
			next.ServeHTTP(rec, r)
			end := time.Since(start)

			log := logEntry{
				Time:     start.Format(time.RFC3339),
				RemoteIP: r.RemoteAddr,
				Host:     r.Host,
				Method:   r.Method,
				URI:      r.RequestURI,
				Status:   rec.Status,
				Latency:  end.String(),
				BytesIn:  r.ContentLength,
				BytesOut: rec.Size,
			}

			logger.Infow("HTTP request",
				"time", log.Time,
				"remote_ip", log.RemoteIP,
				"host", log.Host,
				"method", log.Method,
				"uri", log.URI,
				"status", log.Status,
				"latency", log.Latency,
				"bytes_in", log.BytesIn,
				"bytes_out", log.BytesOut,
				"errorOfLogEntry", log.Error,
			)
		})
	}
}
