// Package config reads application settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"math"
	"net/mail"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Sentry                   Sentry
	Env                      string // "development", "production" or "test"
	Port                     int
	Debug                    bool
	Timezone                 *time.Location
	DefaultPageSize          int
	DatabaseURL              string
	JWT                      JWT
	CustomerAuthEnabled      bool
	CustomerPublicOrigin     string
	Google                   Google
	Yandex                   Google
	SMTP                     SMTP
	Admin                    Admin
	Iiko                     Iiko
	Telegram                 Telegram
	CustomerTelegramBotToken string
	Moneta                   Moneta
	Hotel                    Hotel
	OneC                     OneC
	HotelBooking             HotelBooking
	Upload                   Upload
}

type Sentry struct {
	DSN, Release     string
	TracesSampleRate float64
}

type JWT struct {
	Secret    string
	ExpiresIn time.Duration
}
type Admin struct{ Email, Password, Phone string }
type Iiko struct {
	PromoDiscountTypeID                                                               string
	BaseURL, APIKey, AppID, ClientSecret, OrganizationID, ExternalMenuID, UpdateToken string
	WebhookToken                                                                      string
	SyncInterval                                                                      time.Duration // 0 = no scheduled sync

	// Orders sent to iiko. Without TerminalGroupID and PaymentTypeID orders are not sent.
	TerminalGroupID, PaymentTypeID, PaymentTypeKind string
	// Placeholder address of the iiko order: iiko's legacy address needs a street and a house of its own.
	AddressCity, AddressStreet, AddressHouse string
}
type Telegram struct {
	BaseURL, Token, StaffChatID string
	ProxyURL                    *url.URL
}
type Moneta struct {
	ID         string // shop id, sent to Moneta as MNT_ID
	Secret     string // integrity code from the Moneta cabinet
	TestMode   bool
	URL        string // MONETA.Assistant address the customer is sent to
	SuccessURL string // MNT_SUCCESS_URL; empty = not sent
	FailURL    string // MNT_FAIL_URL; empty = not sent
}
type Hotel struct{ WebhookSecret string }
type OneC struct{ HotelURL, User, Password string }
type HotelBooking struct {
	SMSLogin            string
	SMSKey              string
	CancellationSecret  string
	TelegramChatID      string
	TrustedProxies      []netip.Prefix
	Enabled             bool
	URL, User, Password string
}
type Upload struct{ Dir, PublicBaseURL string }
type SMTP struct {
	Host                              string
	Port                              int
	Username, Password, From, TLSMode string
	Enabled                           bool
}
type Google struct {
	ClientID, ClientSecret, CallbackURL string
	Enabled                             bool
}

// LookupFunc has the signature of os.LookupEnv.
type LookupFunc func(key string) (string, bool)

const defaultJWTSecret = "changeme"

// Load reads the configuration. Pass os.LookupEnv in production code.
func Load(lookup LookupFunc) (Config, error) {
	str := func(key, def string) string {
		if v, ok := lookup(key); ok {
			return v
		}
		return def
	}
	positiveInt := func(key, def string) (int, error) {
		v := str(key, def)
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("%s must be a positive integer, got %q", key, v)
		}
		return n, nil
	}

	var c Config
	var err error

	c.Env = str("APP_ENV", "development")
	switch c.Env {
	case "development", "production", "test":
	default:
		return Config{}, fmt.Errorf("APP_ENV must be development, production or test, got %q", c.Env)
	}

	if c.Port, err = positiveInt("PORT", "3000"); err != nil {
		return Config{}, err
	}
	c.Debug = str("DEBUG", "false") == "true"
	defaultRate := "0.1"
	if c.Env == "development" {
		defaultRate = "1"
	}
	c.Sentry.DSN = str("SENTRY_DSN", "")
	c.Sentry.Release = str("SENTRY_RELEASE", "")
	c.Sentry.TracesSampleRate, err = strconv.ParseFloat(str("SENTRY_TRACES_SAMPLE_RATE", defaultRate), 64)
	if err != nil || math.IsNaN(c.Sentry.TracesSampleRate) || math.IsInf(c.Sentry.TracesSampleRate, 0) || c.Sentry.TracesSampleRate < 0 || c.Sentry.TracesSampleRate > 1 {
		return Config{}, errors.New("SENTRY_TRACES_SAMPLE_RATE must be a finite number between 0 and 1")
	}

	tz := str("APP_TIMEZONE", "Europe/Moscow")
	if c.Timezone, err = time.LoadLocation(tz); err != nil {
		return Config{}, fmt.Errorf("APP_TIMEZONE is invalid: %w", err)
	}

	if c.DefaultPageSize, err = positiveInt("DEFAULT_PAGE_SIZE", "100"); err != nil {
		return Config{}, err
	}
	c.DatabaseURL = str("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/citypark_dev?sslmode=disable")
	c.CustomerAuthEnabled = str("CUSTOMER_AUTH_ENABLED", "false") == "true"
	c.CustomerPublicOrigin = str("CUSTOMER_PUBLIC_ORIGIN", "http://localhost:3001")
	if err := validateCustomerOrigin(c.CustomerPublicOrigin, c.Env); err != nil {
		return Config{}, err
	}
	c.Google = Google{ClientID: str("GOOGLE_CLIENT_ID", ""), ClientSecret: str("GOOGLE_CLIENT_SECRET", ""), CallbackURL: str("GOOGLE_CALLBACK_URL", "")}
	c.Google.Enabled = c.Google.ClientID != "" && c.Google.ClientSecret != "" && c.Google.CallbackURL != ""
	if !c.Google.Enabled && (c.Google.ClientID != "" || c.Google.ClientSecret != "" || c.Google.CallbackURL != "") {
		return Config{}, errors.New("Google configuration is incomplete")
	}
	if c.Google.Enabled && c.Google.CallbackURL != c.CustomerPublicOrigin+"/account/google/callback" {
		return Config{}, errors.New("GOOGLE_CALLBACK_URL must match CUSTOMER_PUBLIC_ORIGIN/account/google/callback")
	}
	c.Yandex = Google{ClientID: str("YANDEX_CLIENT_ID", ""), ClientSecret: str("YANDEX_CLIENT_SECRET", ""), CallbackURL: str("YANDEX_CALLBACK_URL", "")}
	c.Yandex.Enabled = c.Yandex.ClientID != "" && c.Yandex.ClientSecret != "" && c.Yandex.CallbackURL != ""
	if !c.Yandex.Enabled && (c.Yandex.ClientID != "" || c.Yandex.ClientSecret != "" || c.Yandex.CallbackURL != "") {
		return Config{}, errors.New("Yandex configuration is incomplete")
	}
	if c.Yandex.Enabled && c.Yandex.CallbackURL != c.CustomerPublicOrigin+"/account/yandex/callback" {
		return Config{}, errors.New("YANDEX_CALLBACK_URL must match CUSTOMER_PUBLIC_ORIGIN/account/yandex/callback")
	}
	c.SMTP = SMTP{Host: str("SMTP_HOST", ""), Username: str("SMTP_USERNAME", ""), Password: str("SMTP_PASSWORD", ""), From: str("SMTP_FROM", ""), TLSMode: str("SMTP_TLS_MODE", "starttls")}
	if c.SMTP.Port, err = positiveInt("SMTP_PORT", "587"); err != nil || c.SMTP.Port > 65535 {
		return Config{}, errors.New("SMTP_PORT must be between 1 and 65535")
	}
	if c.SMTP.TLSMode != "starttls" && c.SMTP.TLSMode != "tls" {
		return Config{}, errors.New("SMTP_TLS_MODE must be starttls or tls")
	}
	c.SMTP.Enabled = c.SMTP.Host != "" && c.SMTP.Username != "" && c.SMTP.Password != "" && c.SMTP.From != ""
	if c.CustomerAuthEnabled || str("HOTEL_BOOKING_ENABLED", "false") == "true" {
		if c.SMTP.Host == "" || c.SMTP.Username == "" || c.SMTP.Password == "" || c.SMTP.From == "" {
			return Config{}, errors.New("SMTP configuration is incomplete")
		}
	}
	if c.SMTP.Host != "" || c.SMTP.Username != "" || c.SMTP.From != "" {
		if strings.ContainsAny(c.SMTP.Host+c.SMTP.From, "\r\n") || strings.ContainsAny(c.SMTP.Username, "\r\n") {
			return Config{}, errors.New("SMTP headers contain a newline")
		}
		if c.SMTP.From != "" {
			address, e := mail.ParseAddress(c.SMTP.From)
			if e != nil || address.Address != c.SMTP.From {
				return Config{}, errors.New("SMTP_FROM must be a single email address")
			}
		}
	}

	c.JWT.Secret = str("JWT_SECRET", defaultJWTSecret)
	expires := str("JWT_EXPIRES_IN", "24h")
	if c.JWT.ExpiresIn, err = time.ParseDuration(expires); err != nil {
		return Config{}, fmt.Errorf("JWT_EXPIRES_IN is invalid: %w", err)
	}
	if c.Env == "production" && c.JWT.Secret == defaultJWTSecret {
		return Config{}, errors.New("JWT_SECRET must be changed in production")
	}

	c.Admin = Admin{
		Email:    str("ADMIN_EMAIL", "dev@dev.io"),
		Password: str("ADMIN_PASSWORD", "devdevdev"),
		Phone:    str("ADMIN_PHONE", "+79990000000"),
	}

	c.Iiko = Iiko{
		PromoDiscountTypeID: str("IIKO_PROMO_DISCOUNT_TYPE_ID", ""),
		BaseURL:             str("IIKO_BASE_URL", "https://api-ru.iiko.services/api"),
		APIKey:              str("IIKO_API_KEY", ""),
		AppID:               str("IIKO_APP_ID", ""),
		ClientSecret:        str("IIKO_CLIENT_SECRET", ""),
		OrganizationID:      str("IIKO_ORGANIZATION_ID", ""),
		ExternalMenuID:      str("IIKO_EXTERNAL_MENU_ID", ""),
		UpdateToken:         str("IIKO_UPDATE_TOKEN", ""),
		WebhookToken:        str("IIKO_WEBHOOK_TOKEN", ""),

		TerminalGroupID: str("IIKO_TERMINAL_GROUP_ID", ""),
		PaymentTypeID:   str("IIKO_PAYMENT_TYPE_ID", ""),
		PaymentTypeKind: str("IIKO_PAYMENT_TYPE_KIND", "Card"),
		AddressCity:     str("IIKO_ADDRESS_CITY", "Белореченск"),
		AddressStreet:   str("IIKO_ADDRESS_STREET", "Гоголя"),
		AddressHouse:    str("IIKO_ADDRESS_HOUSE", "61"),
	}
	if id := c.Iiko.PromoDiscountTypeID; id != "" && (!regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`).MatchString(id) || id == "00000000-0000-0000-0000-000000000000") {
		return Config{}, fmt.Errorf("IIKO_PROMO_DISCOUNT_TYPE_ID must be a nonzero UUID")
	}
	syncInterval := str("IIKO_SYNC_INTERVAL", "0")
	if c.Iiko.SyncInterval, err = time.ParseDuration(syncInterval); err != nil {
		return Config{}, fmt.Errorf("IIKO_SYNC_INTERVAL is invalid: %w", err)
	}
	if c.Iiko.SyncInterval < 0 {
		return Config{}, fmt.Errorf("IIKO_SYNC_INTERVAL is invalid: must not be negative, got %q", syncInterval)
	}

	c.Telegram = Telegram{
		BaseURL:     str("TELEGRAM_BASE_URL", "https://api.telegram.org"),
		Token:       str("TELEGRAM_TOKEN", ""),
		StaffChatID: str("TELEGRAM_STAFF_CHAT_ID", ""),
	}
	proxyRaw := str("TELEGRAM_PROXY_URL", "")
	if proxyRaw != "" {
		u, parseErr := url.Parse(proxyRaw)
		if parseErr != nil || (u.Scheme != "socks5" && u.Scheme != "socks5h") || u.Hostname() == "" || u.Port() == "" || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
			return Config{}, errors.New("TELEGRAM_PROXY_URL must be a SOCKS5 URL with host and port")
		}
		port, portErr := strconv.Atoi(u.Port())
		if portErr != nil || port < 1 || port > 65535 {
			return Config{}, errors.New("TELEGRAM_PROXY_URL port must be between 1 and 65535")
		}
		c.Telegram.ProxyURL = u
	}
	c.CustomerTelegramBotToken = str("CUSTOMER_TELEGRAM_BOT_TOKEN", "")
	c.Moneta = Moneta{
		ID:         str("MONETA_ID", ""),
		Secret:     str("MONETA_SECRET", ""),
		TestMode:   str("MONETA_TEST_MODE", "false") == "true",
		URL:        str("MONETA_URL", "https://demo.moneta.ru/assistant.htm"),
		SuccessURL: str("MONETA_SUCCESS_URL", "http://localhost:3001/checkout/done"),
		FailURL:    str("MONETA_FAIL_URL", "http://localhost:3001/checkout?payment=failed"),
	}
	c.Hotel = Hotel{WebhookSecret: str("HOTEL_WEBHOOK_SECRET", "")}
	c.OneC = OneC{
		HotelURL: str("ONEC_HOTEL_URL", ""),
		User:     str("ONEC_USER", ""),
		Password: str("ONEC_PASSWORD", ""),
	}
	c.HotelBooking = HotelBooking{
		SMSLogin:           strings.TrimSpace(str("SMS_API_LOGIN", "")),
		SMSKey:             strings.TrimSpace(str("SMS_API_KEY", "")),
		CancellationSecret: str("HOTEL_BOOKING_CANCELLATION_SECRET", ""),
		Enabled:            str("HOTEL_BOOKING_ENABLED", "false") == "true",
		URL:                str("ONEC_BOOKING_URL", ""),
		User:               str("ONEC_BOOKING_USER", ""),
		Password:           str("ONEC_BOOKING_PASSWORD", ""),
		TelegramChatID:     strings.TrimSpace(str("TELEGRAM_HOTEL_CHAT_ID", "")),
	}
	if (c.HotelBooking.SMSLogin == "") != (c.HotelBooking.SMSKey == "") {
		return Config{}, errors.New("SMS_API_LOGIN and SMS_API_KEY must be configured together")
	}
	if c.HotelBooking.CancellationSecret != "" && len(c.HotelBooking.CancellationSecret) < 32 {
		return Config{}, errors.New("HOTEL_BOOKING_CANCELLATION_SECRET must be at least 32 bytes")
	}
	if c.HotelBooking.Enabled && c.HotelBooking.TelegramChatID != "" && strings.TrimSpace(c.Telegram.Token) == "" {
		return Config{}, errors.New("TELEGRAM_TOKEN is required when TELEGRAM_HOTEL_CHAT_ID is configured for hotel bookings")
	}
	if flag := str("HOTEL_BOOKING_ENABLED", "false"); flag != "true" && flag != "false" {
		return Config{}, errors.New("HOTEL_BOOKING_ENABLED must be true or false")
	}
	for _, raw := range strings.Split(str("HOTEL_BOOKING_TRUSTED_PROXIES", ""), ",") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(strings.TrimSpace(raw))
		if err != nil {
			return Config{}, errors.New("HOTEL_BOOKING_TRUSTED_PROXIES must contain comma-separated CIDRs")
		}
		c.HotelBooking.TrustedProxies = append(c.HotelBooking.TrustedProxies, prefix)
	}
	if c.HotelBooking.Enabled {
		b := c.HotelBooking
		u, err := url.Parse(b.URL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") ||
			(c.IsProduction() && u.Scheme != "https") || u.User != nil || u.RawQuery != "" ||
			u.ForceQuery || u.Fragment != "" || u.Opaque != "" || !strings.HasSuffix(u.Path, "/hs/booking/v1") ||
			b.User == "" || strings.ContainsAny(b.User, ":\r\n") || b.Password == "" {
			return Config{}, errors.New("booking configuration requires ONEC_BOOKING_URL ending /hs/booking/v1, separate credentials and HTTPS in production")
		}
	}
	c.Upload = Upload{
		Dir:           str("UPLOAD_DIR", "./uploads"),
		PublicBaseURL: strings.TrimRight(str("PUBLIC_BASE_URL", "http://localhost:3000"), "/"),
	}

	return c, nil
}

func (c Config) IsProduction() bool { return c.Env == "production" }
func (c Config) IsTest() bool       { return c.Env == "test" }

func validateCustomerOrigin(raw, env string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return errors.New("CUSTOMER_PUBLIC_ORIGIN must be an absolute origin")
	}
	if u.Scheme == "https" {
		return nil
	}
	if env != "production" && u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1") {
		return nil
	}
	return errors.New("CUSTOMER_PUBLIC_ORIGIN must use HTTPS")
}
