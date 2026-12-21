package api_test

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContentTypeValidation(t *testing.T) {
	t.Run("content_type_validation", func(t *testing.T) {
		db := newDBForTest(t)
		defer db.Close()

		url := fmt.Sprintf("%s/api/apps", os.Getenv("NEBRASKA_TEST_SERVER_URL"))
		payload := strings.NewReader(`{"name":"test_app"}`)

		// Should reject wrong content-type
		headers := map[string]string{"Content-Type": "text/plain"}
		resp := httpMakeRequest(t, "POST", url, payload, headers)
		defer resp.Body.Close()
		assert.Contains(t, []int{http.StatusBadRequest, http.StatusUnsupportedMediaType}, resp.StatusCode)

		// Should accept correct content-type
		headers = map[string]string{"Content-Type": "application/json"}
		resp = httpMakeRequest(t, "POST", url, strings.NewReader(`{"name":"valid_test"}`), headers)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Should accept content-type with charset
		headers = map[string]string{"Content-Type": "application/json; charset=utf-8"}
		resp = httpMakeRequest(t, "POST", url, strings.NewReader(`{"name":"charset_test"}`), headers)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestMalformedRequestHandling(t *testing.T) {
	t.Run("reject_malformed_json", func(t *testing.T) {
		db := newDBForTest(t)
		defer db.Close()

		url := fmt.Sprintf("%s/api/apps", os.Getenv("NEBRASKA_TEST_SERVER_URL"))
		headers := map[string]string{"Content-Type": "application/json"}

		// Test various malformed JSON cases
		malformedCases := []string{
			`{"name":"test_app","description":}`,      // Invalid JSON syntax
			`{"name":"test_app","description":"test"`, // Incomplete JSON
			`name=test_app&description=test`,          // Non-JSON content
		}

		for _, malformedJSON := range malformedCases {
			resp := httpMakeRequest(t, "POST", url, strings.NewReader(malformedJSON), headers)
			resp.Body.Close()
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		}
	})
}

func TestHTTPRequestValidation(t *testing.T) {
	t.Run("basic_http_request_handling", func(t *testing.T) {
		db := newDBForTest(t)
		defer db.Close()

		url := fmt.Sprintf("%s/api/apps", os.Getenv("NEBRASKA_TEST_SERVER_URL"))

		// Test GET requests work
		resp := httpMakeRequest(t, "GET", url, nil, nil)
		resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Test POST with missing content-type is rejected
		resp = httpMakeRequest(t, "POST", url, strings.NewReader(`{"name":"test"}`), nil)
		resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// Test POST with correct content-type works
		headers := map[string]string{"Content-Type": "application/json"}
		resp = httpMakeRequest(t, "POST", url, strings.NewReader(`{"name":"test_post"}`), headers)
		resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

// TestGroupIDUUIDValidation verifies the version timeline endpoint rejects a
// malformed groupID at request validation, before it can reach the query layer.
// This exercises the generated UUID binding; it is not a substitute for the
// database write canary in pkg/api.
func TestGroupIDUUIDValidation(t *testing.T) {
	db := newDBForTest(t)
	defer db.Close()

	base := os.Getenv("NEBRASKA_TEST_SERVER_URL")

	t.Run("malformed_group_id_is_rejected", func(t *testing.T) {
		payload := url.PathEscape(`00000000-0000-0000-0000-000000000000' OR '1'='1`)
		u := fmt.Sprintf("%s/api/apps/anything/groups/%s/version_timeline?duration=1h", base, payload)

		resp := httpMakeRequest(t, "GET", u, nil, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode,
			"a non-UUID groupID must be rejected at request validation")
	})

	t.Run("well_formed_group_id_passes_validation", func(t *testing.T) {
		u := fmt.Sprintf("%s/api/apps/anything/groups/%s/version_timeline?duration=1h",
			base, "00000000-0000-0000-0000-000000000000")

		resp := httpMakeRequest(t, "GET", u, nil, nil)
		defer resp.Body.Close()
		assert.NotEqual(t, http.StatusBadRequest, resp.StatusCode,
			"a syntactically valid UUID must get past request validation")
	})
}

// TestDurationParamValidation checks that every endpoint taking a duration
// rejects values outside the spec enum with a 400 instead of a 500.
func TestDurationParamValidation(t *testing.T) {
	db := newDBForTest(t)
	defer db.Close()

	app := getAppWithProductID(t, db)
	base := fmt.Sprintf("%s/api/apps/%s/groups/%s/",
		os.Getenv("NEBRASKA_TEST_SERVER_URL"), app.ID, app.Groups[0].ID)

	endpoints := []string{
		"version_timeline?",
		"status_timeline?",
		"instances_stats?",
		"instances?status=0&",
		"instancescount?",
	}

	for _, endpoint := range endpoints {
		name := strings.Split(endpoint, "?")[0]

		for _, duration := range []string{"null", "2d", ""} {
			t.Run(name+"/rejects_"+duration, func(t *testing.T) {
				resp := httpMakeRequest(t, "GET", base+endpoint+"duration="+duration, nil, nil)
				defer resp.Body.Close()

				body, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
				assert.Contains(t, string(body), "duration")
			})
		}

		for _, duration := range []string{"1h", "1d", "7d", "30d"} {
			t.Run(name+"/accepts_"+duration, func(t *testing.T) {
				resp := httpMakeRequest(t, "GET", base+endpoint+"duration="+duration, nil, nil)
				defer resp.Body.Close()

				assert.Equal(t, http.StatusOK, resp.StatusCode)
			})
		}
	}
}
