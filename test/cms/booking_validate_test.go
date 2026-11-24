package cms_test

import (
	"encoding/json"
	"strings"
	"testing"
)

type bookingResponse struct {
	OK      bool            `json:"ok"`
	Error   string          `json:"error"`
	Booking *bookingPayload `json:"booking"`
}

type bookingPayload struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Message string `json:"message"`
	Txt     bool   `json:"txt"`
	Call    bool   `json:"call"`
}

func validateBooking(t *testing.T, bodyJSON string) bookingResponse {
	t.Helper()
	raw := invokeCMS(t, nil, "validate", bodyJSON)
	var resp bookingResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("invalid JSON from CMS: %v\n%s", err, raw)
	}
	return resp
}

func TestValidateBookingBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		body    string
		wantOK  bool
		errLike string 
		check   func(t *testing.T, b bookingPayload)
	}{
		{
			name:    "requires name",
			body:    `{"email":"a@b.com"}`,
			wantOK:  false,
			errLike: "name",
		},
		{
			name:   "requires email or phone",
			body:   `{"name":"Alex","message":"hi"}`,
			wantOK: false,
		},
		{
			name:   "rejects non-object body",
			body:   `null`,
			wantOK: false,
		},
		{
			name:   "accepts name and email",
			body:   `{"name":" Alex ","email":" alex@example.com ","message":"Hello","txt":true,"call":false}`,
			wantOK: true,
			check: func(t *testing.T, b bookingPayload) {
				t.Helper()
				if b.Name != "Alex" || b.Email != "alex@example.com" || !b.Txt {
					t.Fatalf("got %+v", b)
				}
			},
		},
		{
			name:   "accepts name and phone only",
			body:   `{"name":"Pat","phone":"0400000000"}`,
			wantOK: true,
			check: func(t *testing.T, b bookingPayload) {
				t.Helper()
				if b.Phone != "0400000000" || b.Email != "" {
					t.Fatalf("got %+v", b)
				}
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			resp := validateBooking(t, tc.body)

			if resp.OK != tc.wantOK {
				t.Fatalf("ok=%v want %v (error=%q)", resp.OK, tc.wantOK, resp.Error)
			}

			if !tc.wantOK {
				if tc.errLike != "" && !strings.Contains(strings.ToLower(resp.Error), tc.errLike) {
					t.Fatalf("error %q should contain %q", resp.Error, tc.errLike)
				}
				return
			}

			if resp.Booking == nil {
				t.Fatal("missing booking payload")
			}
			if tc.check != nil {
				tc.check(t, *resp.Booking)
			}
		})
	}
}
