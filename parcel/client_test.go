package parcel

import (
	"context"
	"errors"
	"io/ioutil"
	"net/http"
	"strings"
	"testing"

	sendcloud "github.com/afosto/sendcloud-go"
	"github.com/stretchr/testify/assert"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// stubTransport answers every request with the given status and body and
// records the request it got.
func stubTransport(t *testing.T, status int, body string, got **http.Request) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		*got = r
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       ioutil.NopCloser(strings.NewReader(body)),
			Request:    r,
		}, nil
	})
}

func TestCancel(t *testing.T) {
	tests := []struct {
		Name     string
		Status   int
		Body     string
		Want     *sendcloud.CancelStatus
		WantCode int
		WantMsg  string
	}{
		{
			Name:   "cancelled",
			Status: http.StatusOK,
			Body:   `{"status":"cancelled","message":"Parcel has been cancelled"}`,
			Want:   &sendcloud.CancelStatus{Status: "cancelled", Message: "Parcel has been cancelled"},
		},
		{
			Name:   "queued",
			Status: http.StatusAccepted,
			Body:   `{"status":"queued","message":"Parcel cancellation has been queued"}`,
			Want:   &sendcloud.CancelStatus{Status: "queued", Message: "Parcel cancellation has been queued", IsQueued: true},
		},
		{
			Name:     "refused",
			Status:   http.StatusBadRequest,
			Body:     `{"status":"failed","message":"Shipped parcels can no longer be cancelled."}`,
			WantCode: http.StatusBadRequest,
			WantMsg:  "Shipped parcels can no longer be cancelled.",
		},
		{
			Name:     "not found without status body",
			Status:   http.StatusNotFound,
			Body:     `{"error":{"code":404,"message":"Not found"}}`,
			WantCode: http.StatusNotFound,
			WantMsg:  `{"error":{"code":404,"message":"Not found"}}`,
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			var got *http.Request
			stubTransport(t, test.Status, test.Body, &got)

			status, err := New("key", "secret").Cancel(context.Background(), 1234)

			assert.Equal(t, "POST", got.Method)
			assert.Equal(t, "https://panel.sendcloud.sc/api/v2/parcels/1234/cancel", got.URL.String())
			if test.Want != nil {
				assert.NoError(t, err)
				assert.Equal(t, test.Want, status)
				return
			}
			assert.Nil(t, status)
			var scErr *sendcloud.Error
			if assert.True(t, errors.As(err, &scErr)) {
				assert.Equal(t, test.WantCode, scErr.Code)
				assert.Equal(t, test.WantMsg, scErr.Message)
			}
		})
	}
}
