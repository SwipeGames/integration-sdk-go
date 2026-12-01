package swipegames

import (
	coreapiv1 "github.com/swipegames/public-api/api/v1.0/core/types"
	integrationapiv1 "github.com/swipegames/public-api/api/v1.0/swipegames-integration/types"
)

// ── Re-exported types from public-api (core) ──

// User represents a player.
type User = coreapiv1.User

// ErrorResponse is the core API error response.
type ErrorResponse = coreapiv1.ErrorResponse

// PlatformType is the game platform (desktop/mobile).
type PlatformType = coreapiv1.PlatformType

// CreateNewGameResponse is returned when a new game session is created.
type CreateNewGameResponse = coreapiv1.CreateNewGameResponse

// CreateFreeRoundsResponse is returned when a free rounds campaign is created.
type CreateFreeRoundsResponse = coreapiv1.CreateFreeRoundsResponse

// FreeRoundsInfoResponse is returned when querying a free rounds campaign.
type FreeRoundsInfoResponse = coreapiv1.FreeRoundsInfoResponse

// GameInfo contains information about a game.
type GameInfo = coreapiv1.GameInfo

// GameInfoImages contains image URLs for a game.
type GameInfoImages = coreapiv1.GameInfoImages

// BetLineInfo contains bet line information for a specific currency.
type BetLineInfo = coreapiv1.BetLineInfo

// BetLineValue represents a single bet line value.
type BetLineValue = coreapiv1.BetLineValue

// ── Re-exported types from public-api (integration) ──

// BetRequest represents an incoming bet request from the platform.
type BetRequest = integrationapiv1.BetRequest

// BetRequestType is the type of a bet transaction (regular/free/purchase).
type BetRequestType = integrationapiv1.BetRequestType

// WinRequest represents an incoming win request from the platform.
type WinRequest = integrationapiv1.WinRequest

// WinRequestType is the type of a win transaction (regular/free).
type WinRequestType = integrationapiv1.WinRequestType

// RefundRequest represents an incoming refund request from the platform.
type RefundRequest = integrationapiv1.RefundRequest

// BalanceResponse is the response for a balance request.
type BalanceResponse = integrationapiv1.BalanceResponse

// BetResponse is the response for a bet request.
type BetResponse = integrationapiv1.BetResponse

// WinResponse is the response for a win request.
type WinResponse = integrationapiv1.WinResponse

// RefundResponse is the response for a refund request.
type RefundResponse = integrationapiv1.RefundResponse

// ErrorResponseWithCodeAndAction is an error response with optional code and action fields.
type ErrorResponseWithCodeAndAction = integrationapiv1.ErrorResponseWithCodeAndAction

// ErrorResponseWithCodeAndActionCode is the error code for integration error responses.
type ErrorResponseWithCodeAndActionCode = integrationapiv1.ErrorResponseWithCodeAndActionCode

// ErrorResponseWithCodeAndActionAction is the action for integration error responses.
type ErrorResponseWithCodeAndActionAction = integrationapiv1.ErrorResponseWithCodeAndActionAction

// ErrorResponseCode is the error code for core API error responses.
type ErrorResponseCode = coreapiv1.ErrorResponseCode

// ── Re-exported types from public-api (core - GetGames params) ──

// GetGamesParamsAcceptEncoding is the Accept-Encoding header value for GetGames.
type GetGamesParamsAcceptEncoding = coreapiv1.GetGamesParamsAcceptEncoding

// CurrencyFilter is a currency filter for the games list.
type CurrencyFilter = coreapiv1.CurrencyFilter

// ── Re-exported constants ──

const (
	// Platform types
	PlatformDesktop PlatformType = coreapiv1.Desktop
	PlatformMobile  PlatformType = coreapiv1.Mobile

	// GetGames Accept-Encoding
	AcceptEncodingGzip GetGamesParamsAcceptEncoding = coreapiv1.Gzip

	// Currency filters
	CurrencyFilterMain       CurrencyFilter = coreapiv1.Main
	CurrencyFilterMainCrypto CurrencyFilter = coreapiv1.MainCrypto
	CurrencyFilterMainFiat   CurrencyFilter = coreapiv1.MainFiat
	CurrencyFilterSubCrypto  CurrencyFilter = coreapiv1.SubCrypto
	CurrencyFilterSubFiat    CurrencyFilter = coreapiv1.SubFiat
	CurrencyFilterVirtual    CurrencyFilter = coreapiv1.Virtual

	// Bet request types
	BetRequestTypeRegular  BetRequestType = integrationapiv1.BetRequestTypeRegular
	BetRequestTypeFree     BetRequestType = integrationapiv1.BetRequestTypeFree
	BetRequestTypePurchase BetRequestType = integrationapiv1.BetRequestTypePurchase

	// Win request types
	WinRequestTypeRegular WinRequestType = integrationapiv1.WinRequestTypeRegular
	WinRequestTypeFree    WinRequestType = integrationapiv1.WinRequestTypeFree

	// Core API error codes
	CoreErrorCodeAccountBlocked       ErrorResponseCode = coreapiv1.ErrorResponseCodeAccountBlocked
	CoreErrorCodeCurrencyNotSupported ErrorResponseCode = coreapiv1.ErrorResponseCodeCurrencyNotSupported
	CoreErrorCodeGameNotFound         ErrorResponseCode = coreapiv1.ErrorResponseCodeGameNotFound
	CoreErrorCodeLocaleNotSupported   ErrorResponseCode = coreapiv1.ErrorResponseCodeLocaleNotSupported

	// Error codes (integration)
	ErrorCodeAccountBlocked        ErrorResponseWithCodeAndActionCode = integrationapiv1.AccountBlocked
	ErrorCodeBetLimit              ErrorResponseWithCodeAndActionCode = integrationapiv1.BetLimit
	ErrorCodeClientConnectionError ErrorResponseWithCodeAndActionCode = integrationapiv1.ClientConnectionError
	ErrorCodeCurrencyNotSupported  ErrorResponseWithCodeAndActionCode = integrationapiv1.CurrencyNotSupported
	ErrorCodeGameNotFound          ErrorResponseWithCodeAndActionCode = integrationapiv1.GameNotFound
	ErrorCodeInsufficientFunds     ErrorResponseWithCodeAndActionCode = integrationapiv1.InsufficientFunds
	ErrorCodeLocaleNotSupported    ErrorResponseWithCodeAndActionCode = integrationapiv1.LocaleNotSupported
	ErrorCodeLossLimit             ErrorResponseWithCodeAndActionCode = integrationapiv1.LossLimit
	ErrorCodeSessionExpired        ErrorResponseWithCodeAndActionCode = integrationapiv1.SessionExpired
	ErrorCodeSessionNotFound       ErrorResponseWithCodeAndActionCode = integrationapiv1.SessionNotFound
	ErrorCodeTimeLimit             ErrorResponseWithCodeAndActionCode = integrationapiv1.TimeLimit

	// Error actions
	ErrorActionRefresh ErrorResponseWithCodeAndActionAction = integrationapiv1.Refresh
)

// ── SDK-specific types (not in public-api) ──

// CreateNewGameParams contains parameters for creating a new game session.
// CID and ExtCID are automatically added by the client.
type CreateNewGameParams struct {
	GameID                  string       `json:"gameID"`
	Demo                    bool         `json:"demo"`
	Platform                PlatformType `json:"platform"`
	Currency                string       `json:"currency"`
	Locale                  string       `json:"locale"`
	FallbackToDefaultLocale *bool        `json:"fallbackToDefaultLocale,omitempty"`
	SessionID               string       `json:"sessionID,omitempty"`
	ReturnURL               string       `json:"returnURL,omitempty"`
	DepositURL              string       `json:"depositURL,omitempty"`
	InitDemoBalance         string       `json:"initDemoBalance,omitempty"`
	User                    *User        `json:"user,omitempty"`
}

// CreateFreeRoundsParams contains parameters for creating a free rounds campaign.
// CID and ExtCID are automatically added by the client.
type CreateFreeRoundsParams struct {
	ExtID      string   `json:"extID"`
	GameIDs    []string `json:"gameIDs,omitempty"`
	UserIDs    []string `json:"userIDs,omitempty"`
	Currency   string   `json:"currency"`
	Quantity   int      `json:"quantity"`
	BetLine    int      `json:"betLine"`
	ValidFrom  string   `json:"validFrom"`
	ValidUntil string   `json:"validUntil,omitempty"`
}

// CancelFreeRoundsParams contains parameters for canceling a free rounds campaign.
// At least one of ID or ExtID must be provided.
// CID and ExtCID are automatically added by the client.
type CancelFreeRoundsParams struct {
	ID    string `json:"id,omitempty"`
	ExtID string `json:"extID,omitempty"`
}

// GetFreeRoundsInfoParams contains parameters for getting free rounds campaign info.
// At least one of ID or ExtID must be provided.
// CID and ExtCID are automatically added by the client.
type GetFreeRoundsInfoParams struct {
	ID    string `json:"id,omitempty"`
	ExtID string `json:"extID,omitempty"`
}

// GetGamesParams contains optional parameters for the GetGames request.
type GetGamesParams struct {
	// ExcludeBetLines omits betLines from the response when true, reducing payload size.
	ExcludeBetLines *bool `json:"excludeBetLines,omitempty"`

	// CurrencyFilters filters the currencies returned for each game.
	// When provided, each game's currencies and betLines contain only codes
	// matching the filters (plus AdditionalCurrencies).
	CurrencyFilters []CurrencyFilter `json:"currencyFilters,omitempty"`

	// AdditionalCurrencies is an optional list of currency codes to include
	// in addition to those matched by CurrencyFilters. Only meaningful
	// together with CurrencyFilters.
	AdditionalCurrencies []string `json:"additionalCurrencies,omitempty"`

	// AcceptEncoding sets the Accept-Encoding header. Use AcceptEncodingGzip to
	// request gzip compression (recommended — response can exceed 1 MB).
	AcceptEncoding *GetGamesParamsAcceptEncoding `json:"acceptEncoding,omitempty"`
}

// GetBalanceQuery represents parsed query parameters for a balance request.
type GetBalanceQuery struct {
	SessionID string `json:"sessionID"`
}
