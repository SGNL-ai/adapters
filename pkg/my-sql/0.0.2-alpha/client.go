// Copyright 2026 SGNL.ai, Inc.

package mysql

import (
	"context"
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"
	framework "github.com/sgnl-ai/adapter-framework"
	api_adapter_v1 "github.com/sgnl-ai/adapter-framework/api/adapter/v1"
	"github.com/sgnl-ai/adapters/pkg/condexpr"
)

var validSQLIdentifier = regexp.MustCompile(`^[a-zA-Z0-9$_]{1,128}$`)

// validHostname matches a DNS name or IPv4 address, or a bracketed IPv6 literal.
var validHostname = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9._-]{0,253}[a-zA-Z0-9])?|\[[0-9a-fA-F:.]+\])$`)

type Client interface {
	GetPage(ctx context.Context, request *Request) (*Response, *framework.Error)
}

// Request is a request to a MySQL database.
type Request struct {
	// BaseURL is the Base URL of the datasource to query.
	BaseURL string `json:"baseURL"`

	// Username is the user name used to authenticate with the MySQL instance.
	Username string `json:"username"`

	// Password is the password used to authenticate with the MySQL instance.
	Password string `json:"password"`

	// PageSize is the maximum number of objects to return from the entity.
	PageSize int64 `json:"pageSize,omitempty"`

	// EntityConfig contains the entity configuration for the current request.
	EntityConfig framework.EntityConfig

	// A filter to apply to the MySQL request when pulling data for the current entity.
	Filter *condexpr.Condition

	// Cursor identifies the first object of the page to return, as returned by
	// the last request for the entity.
	// nil in the request for the first page.
	Cursor *string `json:"cursor,omitempty"`

	// MySQL database to connect to.
	Database string `json:"database"`

	// UniqueAttributeExternalID is used to specify the unique ID that should be used when ordering results from
	// the specified table.
	UniqueAttributeExternalID string `json:"uniqueAttributeExternalID"`
}

// DatasourceName returns the driver DSN. It is built with mysql.Config rather than string
// formatting, and only fixed, safe driver options are set. Callers must have run
// SimpleSQLValidation first so that no field can smuggle in driver parameters.
func (r *Request) DatasourceName() string {
	cfg := mysql.NewConfig()
	cfg.User = r.Username
	cfg.Passwd = r.Password
	cfg.Net = "tcp"
	cfg.Addr = r.BaseURL
	cfg.DBName = r.Database
	cfg.AllowAllFiles = false
	cfg.AllowCleartextPasswords = false
	cfg.AllowFallbackToPlaintext = false
	cfg.MultiStatements = false
	cfg.InterpolateParams = false

	return cfg.FormatDSN()
}

// validateAddress ensures the address is a plain host or host:port.
func validateAddress(address string) bool {
	host := address

	if h, port, err := net.SplitHostPort(address); err == nil {
		p, err := strconv.Atoi(port)
		if err != nil || p < 1 || p > 65535 {
			return false
		}

		host = h
		if strings.Contains(address, "[") {
			host = "[" + h + "]"
		}
	}

	return len(host) <= 255 && validHostname.MatchString(host)
}

// SimpleSQLValidation performs simple validation on specific fields to prevent SQL Ingestion attacks,
// since we can't use table names or column names in prepared queries which leaves us vulnerable.
func (r *Request) SimpleSQLValidation() *framework.Error {
	if !validSQLIdentifier.MatchString(r.Database) {
		return &framework.Error{
			Message: "SQL database name validation failed: unsupported characters found or length is not in range 1-128.",
			Code:    api_adapter_v1.ErrorCode_ERROR_CODE_INVALID_DATASOURCE_CONFIG,
		}
	}

	if !validateAddress(r.BaseURL) {
		return &framework.Error{
			Message: "SQL datasource address validation failed: must be a hostname or IP address with an optional port.",
			Code:    api_adapter_v1.ErrorCode_ERROR_CODE_INVALID_DATASOURCE_CONFIG,
		}
	}

	if valid := validSQLIdentifier.MatchString(r.EntityConfig.ExternalId); !valid {
		return &framework.Error{
			Message: "SQL table name validation failed: unsupported characters found or length is not in range 1-128.",
			Code:    api_adapter_v1.ErrorCode_ERROR_CODE_INVALID_ENTITY_CONFIG,
		}
	}

	if valid := validSQLIdentifier.MatchString(r.UniqueAttributeExternalID); !valid {
		return &framework.Error{
			Message: "SQL unique attribute validation failed: unsupported characters found or length is not in range 1-128.",
			Code:    api_adapter_v1.ErrorCode_ERROR_CODE_INVALID_ENTITY_CONFIG,
		}
	}

	return nil
}

// Response is a response returned by the datasource.
type Response struct {
	// StatusCode is an HTTP status code.
	StatusCode int `json:"statusCode"`

	// RetryAfterHeader is the Retry-After response HTTP header, if set.
	RetryAfterHeader string `json:"retryAfterHeader"`

	// Objects is the list of objects returned from the datasource.
	// May be empty.
	Objects []map[string]any `json:"objects"`

	// NextCursor is the cursor that identifies the first object of the next page.
	// nil if this is the last page in this full sync.
	NextCursor *string `json:"nextCursor,omitempty"`
}
