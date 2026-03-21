package apierror

import "testing"

func TestConstructors(t *testing.T) {
	cases := []struct {
		name       string
		err        *Error
		wantCode   Code
		wantStatus int
	}{
		{name: "invalid", err: InvalidRequest("bad"), wantCode: CodeInvalidRequest, wantStatus: 400},
		{name: "unauthorized", err: Unauthorized("nope"), wantCode: CodeUnauthorized, wantStatus: 401},
		{name: "forbidden", err: Forbidden("nope"), wantCode: CodeForbidden, wantStatus: 403},
		{name: "not found", err: NotFound("missing"), wantCode: CodeNotFound, wantStatus: 404},
		{name: "internal", err: Internal("oops"), wantCode: CodeInternalError, wantStatus: 500},
	}

	for _, tc := range cases {
		if tc.err.Code != tc.wantCode {
			t.Fatalf("%s: unexpected code: got %s want %s", tc.name, tc.err.Code, tc.wantCode)
		}
		if tc.err.Status != tc.wantStatus {
			t.Fatalf("%s: unexpected status: got %d want %d", tc.name, tc.err.Status, tc.wantStatus)
		}
		if tc.err.Error() != tc.err.Message {
			t.Fatalf("%s: error string mismatch", tc.name)
		}
	}
}
