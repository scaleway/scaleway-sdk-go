package scw

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/scaleway/scaleway-sdk-go/internal/auth"
	"github.com/scaleway/scaleway-sdk-go/internal/testhelpers"
	"github.com/scaleway/scaleway-sdk-go/logger"
)

const (
	testAPIURL                = "https://api.example.com"
	testS3Endpoint            = "https://s3.example.com"
	testS3UsePathStyle        = true
	defaultAPIURL             = "https://api.scaleway.com"
	testAccessKey             = "SCW1234567890ABCDEFG"
	testSecretKey             = "7363616c-6577-6573-6862-6f7579616161" // hint: | xxd -ps -r
	testDefaultOrganizationID = "6170692e-7363-616c-6577-61792e636f6d" // hint: | xxd -ps -r
	testDefaultProjectID      = "6170692e-7363-616c-6577-61792e636f6e"
	testDefaultRegion         = RegionFrPar
	testDefaultZone           = ZoneFrPar1
	testDefaultPageSize       = uint32(5)
	testInsecure              = true
)

func TestNewClientWithNoAuth(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		client, err := NewClient()
		testhelpers.AssertNoError(t, err)

		secretKey, exist := client.GetSecretKey()
		testhelpers.Equals(t, "", secretKey)
		testhelpers.Assert(t, !exist, "secretKey must not exist")

		accessKey, exist := client.GetAccessKey()
		testhelpers.Equals(t, "", accessKey)
		testhelpers.Assert(t, !exist, "accessKey must not exist")
	})
	t.Run("Only access key", func(t *testing.T) {
		client, err := NewClient(WithProfile(&Profile{
			AccessKey: StringPtr(testAccessKey),
		}))
		testhelpers.AssertNoError(t, err)

		secretKey, exist := client.GetSecretKey()
		testhelpers.Equals(t, "", secretKey)
		testhelpers.Assert(t, !exist, "secretKey must not exist")

		accessKey, exist := client.GetAccessKey()
		testhelpers.Assert(t, exist, "accessKey must exist")
		testhelpers.Equals(t, accessKey, testAccessKey)
	})
}

func TestNewClientMultipleClients(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		logger.EnableDebugMode()
		httpClient := &http.Client{}
		_, err := NewClient(WithHTTPClient(httpClient))
		testhelpers.AssertNoError(t, err)

		_, isLogger := httpClient.Transport.(*requestLoggerTransport)
		testhelpers.Assert(t, isLogger, "transport should be a request logger")

		_, err = NewClient(WithHTTPClient(httpClient))
		testhelpers.AssertNoError(t, err)

		transport, isLogger := httpClient.Transport.(*requestLoggerTransport)
		testhelpers.Assert(t, isLogger, "transport should be a request logger")
		_, isLogger = transport.rt.(*requestLoggerTransport)
		testhelpers.Assert(t, !isLogger, "nested transport should not be a request logger")
	})
}

func TestNewClientWithDefaults(t *testing.T) {
	options := []ClientOption{
		WithInsecure(),
	}

	client, err := NewClient(options...)
	testhelpers.AssertNoError(t, err)

	testhelpers.Equals(t, defaultAPIURL, client.apiURL)
	testhelpers.Equals(t, auth.NewNoAuth(), client.auth)
}

func TestNewClientS3Endpoint(t *testing.T) {
	t.Run("Empty S3 endpoint", func(t *testing.T) {
		options := []ClientOption{
			WithInsecure(),
		}

		client, err := NewClient(options...)
		testhelpers.AssertNoError(t, err)

		testhelpers.Equals(t, "", client.s3Endpoint)
	})

	t.Run("Default S3 endpoint for fr-par", func(t *testing.T) {
		options := []ClientOption{
			WithInsecure(),
			WithDefaultRegion("fr-par"),
		}

		client, err := NewClient(options...)
		testhelpers.AssertNoError(t, err)

		testhelpers.Equals(t, "https://s3.fr-par.scw.cloud", client.s3Endpoint)
	})

	t.Run("Default S3 endpoint for nl-ams", func(t *testing.T) {
		options := []ClientOption{
			WithInsecure(),
			WithDefaultRegion("nl-ams"),
		}

		client, err := NewClient(options...)
		testhelpers.AssertNoError(t, err)

		testhelpers.Equals(t, "https://s3.nl-ams.scw.cloud", client.s3Endpoint)
	})

	t.Run("Custom S3 endpoint, with default region", func(t *testing.T) {
		options := []ClientOption{
			WithInsecure(),
			WithDefaultRegion("fr-par"),
			WithS3Endpoint("https://my-s3-endpoint.com"),
		}

		client, err := NewClient(options...)
		testhelpers.AssertNoError(t, err)

		testhelpers.Equals(t, "https://my-s3-endpoint.com", client.s3Endpoint)
	})

	t.Run("Custom S3 endpoint, without default region", func(t *testing.T) {
		options := []ClientOption{
			WithInsecure(),
			WithS3Endpoint("https://my-s3-endpoint.com"),
		}

		client, err := NewClient(options...)
		testhelpers.AssertNoError(t, err)

		testhelpers.Equals(t, "https://my-s3-endpoint.com", client.s3Endpoint)
	})

	t.Run("Custom S3 endpoint, validation error (trailing slash)", func(t *testing.T) {
		options := []ClientOption{
			WithInsecure(),
			WithS3Endpoint("https://my-s3-endpoint.com/"),
		}

		expectedErr := "invalid S3 endpoint 'https://my-s3-endpoint.com/': trailing slash is not allowed"

		_, err := NewClient(options...)
		if err == nil {
			t.Fatal("expected error, got none")
		} else if !strings.Contains(err.Error(), expectedErr) {
			t.Fatalf("expected error to contain '%s', got '%s'", expectedErr, err.Error())
		}
	})
}

func TestNewClientWithOptions(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		someHTTPClient := &http.Client{}

		options := []ClientOption{
			WithAPIURL(testAPIURL),
			WithS3Endpoint(testS3Endpoint),
			WithS3UsePathStyle(testS3UsePathStyle),
			WithAuth(testAccessKey, testSecretKey),
			WithHTTPClient(someHTTPClient),
			WithDefaultOrganizationID(testDefaultOrganizationID),
			WithDefaultProjectID(testDefaultProjectID),
			WithDefaultRegion(testDefaultRegion),
			WithDefaultZone(testDefaultZone),
			WithDefaultPageSize(testDefaultPageSize),
		}

		client, err := NewClient(options...)
		testhelpers.AssertNoError(t, err)

		testhelpers.Equals(t, testAPIURL, client.apiURL)
		testhelpers.Equals(t, auth.NewToken(testAccessKey, testSecretKey), client.auth)

		testhelpers.Equals(t, someHTTPClient, client.httpClient)

		s3Endpoint, exist := client.GetS3Endpoint()
		testhelpers.Equals(t, testS3Endpoint, s3Endpoint)
		testhelpers.Assert(t, exist, "s3Endpoint must exist")

		s3UsePathStyle := client.GetS3UsePathStyle()
		testhelpers.Equals(t, testS3UsePathStyle, s3UsePathStyle)

		defaultOrganizationID, exist := client.GetDefaultOrganizationID()
		testhelpers.Equals(t, testDefaultOrganizationID, defaultOrganizationID)
		testhelpers.Assert(t, exist, "defaultOrganizationID must exist")

		defaultProjectID, exist := client.GetDefaultProjectID()
		testhelpers.Equals(t, testDefaultProjectID, defaultProjectID)
		testhelpers.Assert(t, exist, "defaultProjectID must exist")

		defaultRegion, exist := client.GetDefaultRegion()
		testhelpers.Equals(t, testDefaultRegion, defaultRegion)
		testhelpers.Assert(t, exist, "defaultRegion must exist")

		defaultZone, exist := client.GetDefaultZone()
		testhelpers.Equals(t, testDefaultZone, defaultZone)
		testhelpers.Assert(t, exist, "defaultZone must exist")

		defaultPageSize, exist := client.GetDefaultPageSize()
		testhelpers.Equals(t, testDefaultPageSize, defaultPageSize)
		testhelpers.Assert(t, exist, "defaultPageSize must exist")

		secretKey, exist := client.GetSecretKey()
		testhelpers.Equals(t, testSecretKey, secretKey)
		testhelpers.Assert(t, exist, "secretKey must exist")

		accessKey, exist := client.GetAccessKey()
		testhelpers.Equals(t, testAccessKey, accessKey)
		testhelpers.Assert(t, exist, "accessKey must exist")
	})

	t.Run("With custom profile", func(t *testing.T) {
		profile := &Profile{
			s(testAccessKey),
			s(testSecretKey),
			s(testAPIURL),
			s(testS3Endpoint),
			b(testS3UsePathStyle),
			b(testInsecure),
			s(testDefaultOrganizationID),
			s(testDefaultProjectID),
			s(string(testDefaultRegion)),
			s(string(testDefaultZone)),
			b(true),
			s(testUserAgent),
		}

		client, err := NewClient(WithProfile(profile))
		testhelpers.AssertNoError(t, err)

		testhelpers.Equals(t, auth.NewToken(testAccessKey, testSecretKey), client.auth)
		testhelpers.Equals(t, testAPIURL, client.apiURL)

		var tlsConfig *tls.Config
		switch t := client.httpClient.(*http.Client).Transport.(type) {
		case *http.Transport:
			tlsConfig = t.TLSClientConfig
		case *RateLimitTransport:
			tlsConfig = t.Base.(*http.Transport).TLSClientConfig
		case *requestLoggerTransport:
			switch rt := t.rt.(type) {
			case *http.Transport:
				tlsConfig = rt.TLSClientConfig
			case *RateLimitTransport:
				tlsConfig = rt.Base.(*http.Transport).TLSClientConfig
			}
		}

		testhelpers.Assert(t, tlsConfig != nil, "TLSClientConfig must be not nil")
		testhelpers.Equals(t, testInsecure, tlsConfig.InsecureSkipVerify)

		s3Endpoint, exist := client.GetS3Endpoint()
		testhelpers.Equals(t, testS3Endpoint, s3Endpoint)
		testhelpers.Assert(t, exist, "s3Endpoint must exist")

		s3UsePathStyle := client.GetS3UsePathStyle()
		testhelpers.Equals(t, testS3UsePathStyle, s3UsePathStyle)

		defaultOrganizationID, exist := client.GetDefaultOrganizationID()
		testhelpers.Equals(t, testDefaultOrganizationID, defaultOrganizationID)
		testhelpers.Assert(t, exist, "defaultOrganizationID must exist")

		defaultProjectID, exist := client.GetDefaultProjectID()
		testhelpers.Equals(t, testDefaultProjectID, defaultProjectID)
		testhelpers.Assert(t, exist, "defaultProjectID must exist")

		defaultRegion, exist := client.GetDefaultRegion()
		testhelpers.Equals(t, testDefaultRegion, defaultRegion)
		testhelpers.Assert(t, exist, "defaultRegion must exist")

		defaultZone, exist := client.GetDefaultZone()
		testhelpers.Equals(t, testDefaultZone, defaultZone)
		testhelpers.Assert(t, exist, "defaultZone must exist")

		_, exist = client.GetDefaultPageSize()
		testhelpers.Assert(t, !exist, "defaultPageSize must not exist")

		secretKey, exist := client.GetSecretKey()
		testhelpers.Equals(t, testSecretKey, secretKey)
		testhelpers.Assert(t, exist, "secretKey must exist")

		accessKey, exist := client.GetAccessKey()
		testhelpers.Equals(t, testAccessKey, accessKey)
		testhelpers.Assert(t, exist, "accessKey must exist")
	})
}

type fakeHTTPClient struct{}

func (fakeHTTPClient) Do(*http.Request) (*http.Response, error) {
	return nil, nil
}

type fakeTransport struct{}

func (fakeTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, nil
}

type fakeAltTransport struct {
	insecure bool
}

func (f *fakeAltTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, nil
}

func (f *fakeAltTransport) SetInsecureTransport() {
	f.insecure = true
}

// TestSetInsecureMode test if setInsecureMode panic when given custom HTTP client
func TestSetInsecureMode(t *testing.T) {
	var buf bytes.Buffer
	logger.DefaultLogger.Init(&buf, logger.LogLevelWarning)

	// custom Transport client
	clientWithFakeTransport := newHTTPClient(nil)
	clientWithFakeTransport.Transport = fakeTransport{}
	setInsecureMode(clientWithFakeTransport)

	// custom Alt transport client
	customTransport := &fakeAltTransport{}
	clientWithFakeTransport.Transport = customTransport
	setInsecureMode(clientWithFakeTransport)
	testhelpers.Equals(t, true, customTransport.insecure)

	// custom HTTP client
	setInsecureMode(fakeHTTPClient{})

	// check log messages
	lines := strings.Split(buf.String(), "\n")
	getLogMessage := func(s string) string {
		return strings.Join(strings.Split(s, " ")[3:], " ")
	}
	testhelpers.Equals(t, "client: cannot use insecure mode with Transport client of type scw.fakeTransport", getLogMessage(lines[0]))
	testhelpers.Equals(t, "client: cannot use insecure mode with HTTP client of type scw.fakeHTTPClient", getLogMessage(lines[1]))

	logger.DefaultLogger.Init(os.Stderr, logger.LogLevelWarning)
}

func TestNewClientWithMaxRetries(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		client, err := NewClient(WithoutAuth(), WithAPIURL(testAPIURL))
		testhelpers.AssertNoError(t, err)

		rlTransport, ok := client.httpClient.(*http.Client).Transport.(*RateLimitTransport)
		testhelpers.Assert(t, ok, "transport must be *RateLimitTransport")
		testhelpers.Equals(t, defaultMaxRetries, rlTransport.MaxRetries)
	})

	t.Run("custom", func(t *testing.T) {
		client, err := NewClient(WithoutAuth(), WithAPIURL(testAPIURL), WithMaxRetries(0))
		testhelpers.AssertNoError(t, err)

		rlTransport, ok := client.httpClient.(*http.Client).Transport.(*RateLimitTransport)
		testhelpers.Assert(t, ok, "transport must be *RateLimitTransport")
		testhelpers.Equals(t, 0, rlTransport.MaxRetries)
	})

	t.Run("custom non-zero", func(t *testing.T) {
		client, err := NewClient(WithoutAuth(), WithAPIURL(testAPIURL), WithMaxRetries(3))
		testhelpers.AssertNoError(t, err)

		rlTransport, ok := client.httpClient.(*http.Client).Transport.(*RateLimitTransport)
		testhelpers.Assert(t, ok, "transport must be *RateLimitTransport")
		testhelpers.Equals(t, 3, rlTransport.MaxRetries)
	})
}

// TestSetInsecureModeRateLimitTransport verifies that insecure mode actually
// disables certificate verification on the transport used by RoundTrip.
func TestSetInsecureModeRateLimitTransport(t *testing.T) {
	// Use a self-signed certificate
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Build the SDK HTTP client and enable insecure mode
	httpClient := newHTTPClient(nil)
	setInsecureMode(httpClient)

	// A request must succeed despite the self-signed cert
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
	testhelpers.AssertNoError(t, err)

	resp, err := httpClient.Do(req)
	testhelpers.AssertNoError(t, err)
	testhelpers.Equals(t, http.StatusOK, resp.StatusCode)
	_ = resp.Body.Close()
}

func TestNewVariableFromType(t *testing.T) {
	type fakeType struct {
		plop int
	}

	testhelpers.Equals(t, &fakeType{}, newVariableFromType(&fakeType{3}))
}

func TestClientGetAPIMetadata(t *testing.T) {
	t.Run("APIMetadata", func(t *testing.T) {
		client, err := NewClient()
		testhelpers.AssertNoError(t, err)

		metadata, err := client.GetAPIMetadata()
		testhelpers.AssertNoError(t, err)
		testhelpers.Equals(t, "scw.eu", metadata.Domain)
		testhelpers.Equals(t, "scw", metadata.Partition)
		testhelpers.Equals(t, "external", metadata.Platform)

		// let's make sure the client cannot call home anymore
		// (in fact, if it tries to use httpClient, it will panic)
		client.httpClient = nil
		metadata, err = client.GetAPIMetadata()
		testhelpers.AssertNoError(t, err)
		testhelpers.Equals(t, "scw.eu", metadata.Domain)
		testhelpers.Equals(t, "scw", metadata.Partition)
		testhelpers.Equals(t, "external", metadata.Platform)
	})
}

type rateLimitResponse struct {
	code    int
	headers http.Header
}

func TestRateLimit(t *testing.T) {
	cases := []struct {
		name             string
		responses        []rateLimitResponse
		maxRetries       int
		expectedStatus   string
		expectedHeader   http.Header
		expectedHitCount int32
	}{
		{
			name: "basic 200 with standard RateLimit-* headers",
			responses: []rateLimitResponse{
				{
					code:    http.StatusOK,
					headers: http.Header{"RateLimit-Limit": {"50, 50;w=60"}, "RateLimit-Remaining": {"49"}, "RateLimit-Reset": {"2"}},
				},
			},
			maxRetries:       1,
			expectedStatus:   "200 OK",
			expectedHeader:   http.Header{"Ratelimit-Limit": {"50, 50;w=60"}, "Ratelimit-Remaining": {"49"}, "Ratelimit-Reset": {"2"}},
			expectedHitCount: 1,
		},
		{
			name: "429 then success on retry",
			responses: []rateLimitResponse{
				{
					code:    http.StatusTooManyRequests,
					headers: http.Header{"RateLimit-Remaining": {"0"}, "RateLimit-Reset": {"0"}, "Retry-After": {"0"}},
				},
				{
					code:    http.StatusOK,
					headers: http.Header{"RateLimit-Remaining": {"49"}, "RateLimit-Reset": {"2"}},
				},
			},
			maxRetries:       1,
			expectedStatus:   "200 OK",
			expectedHeader:   http.Header{"Ratelimit-Remaining": {"49"}, "Ratelimit-Reset": {"2"}},
			expectedHitCount: 2,
		},
		{
			name: "429 with no Retry-After falls back to backoff retry",
			responses: []rateLimitResponse{
				{
					code:    http.StatusTooManyRequests,
					headers: http.Header{},
				},
				{
					code:    http.StatusOK,
					headers: http.Header{"RateLimit-Remaining": {"49"}, "RateLimit-Reset": {"2"}},
				},
			},
			maxRetries:       1,
			expectedStatus:   "200 OK",
			expectedHeader:   http.Header{"Ratelimit-Remaining": {"49"}, "Ratelimit-Reset": {"2"}},
			expectedHitCount: 2,
		},
		{
			name: "429 without Retry-After honors RateLimit-Reset",
			responses: []rateLimitResponse{
				{
					code:    http.StatusTooManyRequests,
					headers: http.Header{"RateLimit-Remaining": {"0"}, "RateLimit-Reset": {"2"}},
				},
				{
					code:    http.StatusOK,
					headers: http.Header{"RateLimit-Remaining": {"49"}, "RateLimit-Reset": {"2"}},
				},
			},
			maxRetries:       1,
			expectedStatus:   "200 OK",
			expectedHeader:   http.Header{"Ratelimit-Remaining": {"49"}, "Ratelimit-Reset": {"2"}},
			expectedHitCount: 2,
		},
		{
			name: "429 with malformed Retry-After falls back to backoff retry",
			responses: []rateLimitResponse{
				{
					code:    http.StatusTooManyRequests,
					headers: http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"0"}, "Retry-After": {"not-a-number"}},
				},
				{
					code:    http.StatusOK,
					headers: http.Header{"X-Ratelimit-Remaining": {"49"}, "X-Ratelimit-Reset": {"2"}},
				},
			},
			maxRetries:       1,
			expectedStatus:   "200 OK",
			expectedHeader:   http.Header{"X-Ratelimit-Remaining": {"49"}, "X-Ratelimit-Reset": {"2"}},
			expectedHitCount: 2,
		},
		{
			name: "429 retry exhaustion returns last 429",
			responses: []rateLimitResponse{
				{
					code:    http.StatusTooManyRequests,
					headers: http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"0"}, "Retry-After": {"0"}},
				},
				{
					code:    http.StatusTooManyRequests,
					headers: http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"0"}, "Retry-After": {"0"}},
				},
			},
			maxRetries:       1,
			expectedStatus:   "429 Too Many Requests",
			expectedHeader:   http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"0"}, "Retry-After": {"0"}},
			expectedHitCount: 2,
		},
		{
			name: "malformed rate-limit headers do not crash",
			responses: []rateLimitResponse{
				{
					code:    http.StatusOK,
					headers: http.Header{"X-Ratelimit-Limit": {"not-a-number"}, "X-Ratelimit-Remaining": {"abc"}, "X-Ratelimit-Reset": {"xyz"}},
				},
			},
			maxRetries:       1,
			expectedStatus:   "200 OK",
			expectedHeader:   http.Header{"X-Ratelimit-Limit": {"not-a-number"}, "X-Ratelimit-Remaining": {"abc"}, "X-Ratelimit-Reset": {"xyz"}},
			expectedHitCount: 1,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var hitCount int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hitCount++
				idx := hitCount - 1
				if int(idx) >= len(c.responses) {
					idx = int32(len(c.responses)) - 1
				}

				resp := c.responses[idx]

				for k, v := range resp.headers {
					for _, val := range v {
						w.Header().Set(k, val)
					}
				}

				w.WriteHeader(resp.code)
			}))
			defer server.Close()

			client := newHTTPClient(nil)
			tp := client.Transport.(*RateLimitTransport)
			tp.MaxRetries = c.maxRetries

			req, err := http.NewRequestWithContext(
				t.Context(), http.MethodPost, server.URL, bytes.NewBufferString("{}"),
			)
			testhelpers.AssertNoError(t, err)

			req.Header.Set("Content-Type", "application/json; charset=UTF-8")

			resp, err := client.Do(req)
			testhelpers.AssertNoError(t, err)

			defer func() {
				err := resp.Body.Close()
				if err != nil {
					t.Fatalf("could not close http response: %v\n", err)
				}
			}()

			testhelpers.Equals(t, c.expectedStatus, resp.Status)
			testhelpers.HeaderContains(t, c.expectedHeader, resp.Header)
			testhelpers.Equals(t, c.expectedHitCount, hitCount)
		})
	}
}

// TestClampRetryAfterSeconds verifies that the retry wait is floored by the
// exponential backoff and capped by maxBackoffSeconds, whatever the server
// sends in Retry-After.
func TestClampRetryAfterSeconds(t *testing.T) {
	cases := []struct {
		name          string
		retryAfterSec int
		retry         int
		expected      int
	}{
		{name: "zero raised to first-retry floor", retryAfterSec: 0, retry: 0, expected: 1},
		{name: "zero raised to exponential floor", retryAfterSec: 0, retry: 3, expected: 8},
		{name: "floor capped at max", retryAfterSec: 0, retry: 5, expected: 30},
		{name: "floor capped at max on later retries", retryAfterSec: 0, retry: 63, expected: 30},
		{name: "huge Retry-After capped", retryAfterSec: 86400, retry: 2, expected: 30},
		{name: "in-range value unchanged", retryAfterSec: 10, retry: 1, expected: 10},
		{name: "negative raised to floor", retryAfterSec: -5, retry: 0, expected: 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			testhelpers.Equals(t, c.expected, clampRetryAfterSeconds(c.retryAfterSec, c.retry))
		})
	}
}

// TestParseRateLimitHeaders verifies parsing of the RateLimit-Remaining and
// RateLimit-Reset values. Missing or malformed values make the whole pair
// invalid (ok=false).
func TestParseRateLimitHeaders(t *testing.T) {
	cases := []struct {
		name          string
		remaining     string
		reset         string
		expectedRem   int
		expectedReset int
		ok            bool
	}{
		{name: "single pair", remaining: "49", reset: "2", expectedRem: 49, expectedReset: 2, ok: true},
		{name: "zero remaining", remaining: "0", reset: "3600", expectedRem: 0, expectedReset: 3600, ok: true},
		{name: "whitespace trimmed", remaining: " 49 ", reset: " 2 ", expectedRem: 49, expectedReset: 2, ok: true},
		{name: "empty", remaining: "", reset: "", expectedRem: 0, expectedReset: 0, ok: false},
		{name: "missing remaining", remaining: "", reset: "2", expectedRem: 0, expectedReset: 0, ok: false},
		{name: "missing reset", remaining: "49", reset: "", expectedRem: 0, expectedReset: 0, ok: false},
		{name: "garbage remaining", remaining: "not-a-number", reset: "60", expectedRem: 0, expectedReset: 0, ok: false},
		{name: "garbage reset", remaining: "5", reset: "not-a-number", expectedRem: 0, expectedReset: 0, ok: false},
		{name: "negative remaining rejected", remaining: "-5", reset: "60", expectedRem: 0, expectedReset: 0, ok: false},
		{name: "negative reset rejected", remaining: "5", reset: "-1", expectedRem: 0, expectedReset: 0, ok: false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rem, reset, ok := parseRateLimitHeaders(c.remaining, c.reset)
			testhelpers.Equals(t, c.ok, ok)
			if ok {
				testhelpers.Equals(t, c.expectedRem, rem)
				testhelpers.Equals(t, c.expectedReset, reset)
			}
		})
	}
}

// TestGetRateLimitHeader verifies that the standard RateLimit-* header names
// are preferred, with the legacy "X-" prefixed variants used as a fallback.
func TestGetRateLimitHeader(t *testing.T) {
	newHeader := func(pairs [][2]string) http.Header {
		h := http.Header{}
		for _, p := range pairs {
			h.Set(p[0], p[1])
		}
		return h
	}

	cases := []struct {
		name   string
		header http.Header
		key    string
		want   string
	}{
		{name: "standard name preferred", key: "RateLimit-Remaining", header: newHeader([][2]string{
			{"RateLimit-Remaining", "49"}, {"X-Ratelimit-Remaining", "99"},
		}), want: "49"},
		{name: "legacy X- variant fallback", key: "RateLimit-Remaining", header: newHeader([][2]string{
			{"X-Ratelimit-Remaining", "99"},
		}), want: "99"},
		{name: "standard name only", key: "RateLimit-Reset", header: newHeader([][2]string{
			{"RateLimit-Reset", "2"},
		}), want: "2"},
		{name: "missing header", key: "RateLimit-Remaining", header: http.Header{}, want: ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			testhelpers.Equals(t, c.want, getRateLimitHeader(c.header, c.key))
		})
	}
}

// TestRateLimitStateUpdate verifies that the shared state is updated from the
// standard RateLimit-* headers (with the legacy X- variant as a fallback), and
// that malformed values leave the state untouched instead of zero-filling it
// with garbage.
func TestRateLimitStateUpdate(t *testing.T) {
	t.Run("exhausted remaining waits until reset", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Ratelimit-Remaining", "0")
			w.Header().Set("Ratelimit-Reset", "2")
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := newHTTPClient(nil)
		tp := client.Transport.(*RateLimitTransport)

		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
		testhelpers.AssertNoError(t, err)
		resp, err := client.Do(req)
		testhelpers.AssertNoError(t, err)
		_ = resp.Body.Close()

		testhelpers.Equals(t, 0, tp.State.remaining)
		wait := tp.State.getWaitDuration()
		testhelpers.Assert(t, wait > 0 && wait <= 2*time.Second,
			"expected to wait until the window resets (~2s), got %s", wait)
	})

	t.Run("legacy X- header names are still honored", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Ratelimit-Remaining", "0")
			w.Header().Set("X-Ratelimit-Reset", "2")
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := newHTTPClient(nil)
		tp := client.Transport.(*RateLimitTransport)

		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
		testhelpers.AssertNoError(t, err)
		resp, err := client.Do(req)
		testhelpers.AssertNoError(t, err)
		_ = resp.Body.Close()

		testhelpers.Equals(t, 0, tp.State.remaining)
		wait := tp.State.getWaitDuration()
		testhelpers.Assert(t, wait > 0 && wait <= 2*time.Second,
			"expected to wait until the window resets (~2s), got %s", wait)
	})

	t.Run("standard name wins over legacy X- variant", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Ratelimit-Remaining", "0")
			w.Header().Set("Ratelimit-Reset", "30")
			w.Header().Set("X-Ratelimit-Remaining", "49")
			w.Header().Set("X-Ratelimit-Reset", "2")
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := newHTTPClient(nil)
		tp := client.Transport.(*RateLimitTransport)

		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
		testhelpers.AssertNoError(t, err)
		resp, err := client.Do(req)
		testhelpers.AssertNoError(t, err)
		_ = resp.Body.Close()

		testhelpers.Equals(t, 0, tp.State.remaining)
		wait := tp.State.getWaitDuration()
		testhelpers.Assert(t, wait > 2*time.Second && wait <= maxBackoffSeconds*time.Second,
			"expected the standard header value to win (~30s), got %s", wait)
	})

	t.Run("malformed values are skipped, not zero-filled", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Ratelimit-Remaining", "abc")
			w.Header().Set("Ratelimit-Reset", "60")
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := newHTTPClient(nil)
		tp := client.Transport.(*RateLimitTransport)

		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
		testhelpers.AssertNoError(t, err)
		resp, err := client.Do(req)
		testhelpers.AssertNoError(t, err)
		_ = resp.Body.Close()

		// State must be untouched: remaining stays at its initial value and
		// no wait is imposed.
		testhelpers.Equals(t, 1, tp.State.remaining)
		testhelpers.Equals(t, time.Duration(0), tp.State.getWaitDuration())
	})
}

// TestRateLimitContextCancelsRetryWait verifies that a context deadline
// aborts a 429 retry wait instead of sleeping the full backoff. This is the
// mechanism http.Client.Timeout (defaultClientTimeout) relies on to bound
// the whole call, including retry sleeps and the response body read.
func TestRateLimitContextCancelsRetryWait(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	client := newHTTPClient(nil)
	testhelpers.Equals(t, defaultClientTimeout, client.Timeout)
	tp := client.Transport.(*RateLimitTransport)
	tp.MaxRetries = 5

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	testhelpers.AssertNoError(t, err)

	start := time.Now()
	resp, err := client.Do(req)
	if resp != nil {
		_ = resp.Body.Close()
	}

	elapsed := time.Since(start)

	testhelpers.Assert(t, err != nil, "expected the context deadline to abort the request")
	testhelpers.Assert(
		t, elapsed < 30*time.Second,
		"the 30s Retry-After backoff must be cut short by the deadline, took %s", elapsed,
	)
}

// TestRateLimitNonReplayableBody verifies that a 429 retry does NOT re-send a
// request whose body cannot be safely replayed.
func TestRateLimitNonReplayableBody(t *testing.T) {
	const payload = `{"name":"non-replayable-upload"}`

	var bodies []string
	var hitCount int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitCount++
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			return
		}
		bodies = append(bodies, string(body))

		if hitCount == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newHTTPClient(nil)
	tp := client.Transport.(*RateLimitTransport)
	tp.MaxRetries = 1

	// io.NopCloser wraps a *bytes.Reader so that http.NewRequestWithContext
	// cannot detect it as one of the known replayable types and therefore
	// leaves req.GetBody == nil. This mimics the io.Reader / *File upload path
	// from ScalewayRequest.SetBody.
	req, err := http.NewRequestWithContext(
		context.Background(), http.MethodPost, server.URL,
		io.NopCloser(bytes.NewReader([]byte(payload))),
	)
	testhelpers.AssertNoError(t, err)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")

	resp, err := client.Do(req)
	testhelpers.AssertNoError(t, err)

	// The body is not safely replayable (GetBody == nil), so the transport must
	// NOT retry: the caller receives the 429 and the server is hit exactly once
	// with the full, intact payload.
	testhelpers.Equals(t, 1, len(bodies))
	testhelpers.Equals(t, payload, bodies[0])
	testhelpers.Equals(t, "429 Too Many Requests", resp.Status)
	_ = resp.Body.Close()
}

func TestClientGetAPIMetadataConcurrent(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		time.Sleep(50 * time.Millisecond) // keep the first request in flight while the other goroutines start
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"platform":"external","partition":"scw","domain":"scw.eu"}`))
	}))
	defer server.Close()

	client, err := NewClient(WithAPIURL(server.URL))
	testhelpers.AssertNoError(t, err)

	const n = 10
	domains := make([]string, n)
	errs := make([]error, n)

	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			metadata, err := client.GetAPIMetadata()
			domains[i], errs[i] = metadata.Domain, err
		})
	}
	wg.Wait()

	for i := range n {
		testhelpers.AssertNoError(t, errs[i])
		testhelpers.Equals(t, "scw.eu", domains[i])
	}
	testhelpers.Equals(t, int32(1), hits.Load())
}
