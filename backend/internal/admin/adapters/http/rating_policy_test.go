package http

import (
	"net/http/httptest"
	"strings"
	"tecnocable-go/backend/internal/admin/application"
	"testing"
)

func TestRatingPolicyConflictAndValidationHTTPStatus(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
		code   string
	}{{application.ErrRatingPolicyChanged, 409, "RATING_POLICY_CHANGED"}, {application.ErrRatingPolicyInvalid, 400, "INVALID_RATING_POLICY"}, {application.ErrForbidden, 403, "FORBIDDEN"}} {
		response := httptest.NewRecorder()
		writeRatingPolicyError(response, test.err)
		if response.Code != test.status || !strings.Contains(response.Body.String(), test.code) {
			t.Fatalf("response=%d %s", response.Code, response.Body.String())
		}
	}
}
