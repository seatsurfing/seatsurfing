package config

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RemotePluginConfig describes one remote plugin the host should connect to
// over gRPC - see PLUGINS_CONFIG below. Routing information (base path,
// legacy route prefixes) is not part of this config - it's fetched live
// from the plugin itself over gRPC at startup (see app.resolvePluginRoutes),
// so it never has to be hand-duplicated here.
type RemotePluginConfig struct {
	Name    string `json:"name"`
	Address string `json:"address"` // e.g. "subscription-plugin:50051"
	Token   string `json:"token"`   // shared secret the host presents when dialing this plugin
	TLS     bool   `json:"tls"`
}

type Config struct {
	PublicListenAddr                    string
	PostgresURL                         string
	JwtPrivateKey                       *rsa.PrivateKey
	JwtPublicKey                        *rsa.PublicKey
	StaticUiPath                        string
	MailService                         string
	MailSenderAddress                   string
	SMTPHost                            string
	SMTPPort                            int
	SMTPStartTLS                        bool
	SMTPInsecureSkipVerify              bool
	SMTPAuth                            bool
	SMTPAuthUser                        string
	SMTPAuthPass                        string
	SMTPAuthMethod                      string
	ACSHost                             string
	ACSAccessKey                        string
	MockSendmail                        bool
	Development                         bool
	DevUIProxyTarget                    string // host:port of the UI dev server that /ui/* is proxied to when Development is enabled
	InitOrgName                         string
	InitOrgUser                         string
	InitOrgPass                         string
	InitOrgLanguage                     string
	InitOrgDomain                       string
	FeatureFlags                        []string // parsed from FEATURE_FLAGS, e.g. "ALLOW_ORG_DELETE,DOMAIN_VERIFICATION"
	AllowOrgDelete                      bool
	LoginProtectionMaxFails             int
	LoginProtectionSlidingWindowSeconds int
	LoginProtectionBanMinutes           int
	AuthEventRetentionDays              int
	CryptKey                            string
	FilesystemBasePath                  string
	Plugins                             []RemotePluginConfig
	HostAPIListenAddr                   string
	HostAPIToken                        string
	PluginCallTimeout                   time.Duration
	PluginMaxMsgSize                    int
	PublicScheme                        string
	PublicPort                          int
	CacheType                           string // "valkey" or "default"
	ValkeyHosts                         []string
	ValkeyUsername                      string
	ValkeyPassword                      string
	DNSServer                           string // DNS server address for custom resolver
	DisablePasswordLogin                bool   // Disable password login for all users (only allow OAuth2 and SSO)
	CORSOrigins                         []string
	RateLimit                           int
	RateLimitPeriod                     string // e.g., "1-M" for 1 minute
	MaxSessionsPerUser                  int    // Maximum number of concurrent sessions per user
	WebAuthnRPDisplayName               string
	MaxPasskeysPerUser                  int  // Maximum number of passkeys a single user may register
	DisableVersionCheck                 bool // Disable polling seatsurfing.io for latest version information
	DisableAnonymousUsageStats          bool // Disable sending anonymous usage statistics for this installation
	DisableInstallIDExposure            bool // Disable exposing the install ID via public API
	DomainVerification                  bool // Require DNS TXT ownership verification before a custom domain becomes active (cloud). When off, domains added through the API are active immediately (self-hosted default).
	BlockPrivateOutbound                bool // Refuse outgoing requests to user-configured URLs (OAuth endpoints, CalDAV servers) that resolve to loopback, private or link-local addresses (cloud).
}

var _configInstance *Config
var _configOnce sync.Once

func GetConfig() *Config {
	_configOnce.Do(func() {
		_configInstance = &Config{}
		_configInstance.ReadConfig()
	})
	return _configInstance
}

func (c *Config) ReadConfig() {
	log.Println("Reading config …")
	c.Development = (c.getEnv("DEV", "0") == "1")
	if c.Development {
		log.Println("⚠️  Warning: Development mode is enabled, do *not* use this in production environments!")
	}
	c.DevUIProxyTarget = c.getEnv("DEV_UI_PROXY_TARGET", "localhost:3000")
	c.PublicListenAddr = c.getEnv("PUBLIC_LISTEN_ADDR", "0.0.0.0:8080")
	c.StaticUiPath = strings.TrimSuffix(c.getEnv("STATIC_UI_PATH", "/app/ui"), "/") + "/"
	c.PostgresURL = c.getEnv("POSTGRES_URL", "postgres://postgres:root@localhost/seatsurfing?sslmode=disable")

	privateKeyFile := c.getEnv("JWT_PRIVATE_KEY", "")
	privateKey, err := c.loadPrivateKey(privateKeyFile)
	if privateKeyFile != "" && err != nil {
		log.Println("⚠️  Warning: Loading private key failed", err)
	}
	publicKeyFile := c.getEnv("JWT_PUBLIC_KEY", "")
	publicKey, err := c.loadPublicKey(publicKeyFile)
	if publicKeyFile != "" && err != nil {
		log.Println("⚠️  Warning: Loading public key failed", err)
	}
	if publicKey == nil || privateKey == nil {
		log.Println("⚠️  Warning: No valid JWT_PRIVATE_KEY or JWT_PUBLIC_KEY set. Generating a temporary random private/public key pair …")
		privkey, _ := rsa.GenerateKey(rand.Reader, 2048)
		c.JwtPrivateKey = privkey
		c.JwtPublicKey = &privkey.PublicKey
	} else {
		c.JwtPrivateKey = privateKey
		c.JwtPublicKey = publicKey
	}

	c.SMTPHost = c.getEnv("SMTP_HOST", "127.0.0.1")
	c.SMTPPort = c.getEnvInt("SMTP_PORT", 25)
	c.SMTPStartTLS = (c.getEnv("SMTP_START_TLS", "0") == "1")
	c.SMTPInsecureSkipVerify = (c.getEnv("SMTP_INSECURE_SKIP_VERIFY", "0") == "1")
	if c.SMTPInsecureSkipVerify {
		log.Println("⚠️  Warning: SMTP_INSECURE_SKIP_VERIFY is enabled, do *not* use this in production environments!")
	}

	c.SMTPAuth = (c.getEnv("SMTP_AUTH", "0") == "1")
	c.SMTPAuthUser = c.getEnv("SMTP_AUTH_USER", "")
	c.SMTPAuthPass = c.getEnv("SMTP_AUTH_PASS", "")
	c.SMTPAuthMethod = strings.ToUpper(c.getEnv("SMTP_AUTH_METHOD", "PLAIN"))
	if c.SMTPAuthMethod != "PLAIN" && c.SMTPAuthMethod != "LOGIN" {
		log.Println("⚠️  Warning: Invalid SMTP_AUTH_METHOD set. Only 'PLAIN' and 'LOGIN' are allowed. Defaulting to 'PLAIN'.")
		c.SMTPAuthMethod = "PLAIN"
	}
	c.MailSenderAddress = c.getEnv("MAIL_SENDER_ADDRESS", "no-reply@localhost")
	if c.MailSenderAddress == "" {
		// Deprecated
		c.MailSenderAddress = c.getEnv("SMTP_SENDER_ADDRESS", "no-reply@localhost")
	}
	c.MailService = strings.ToLower(c.getEnv("MAIL_SERVICE", "smtp"))
	if c.MailService != "smtp" && c.MailService != "acs" {
		log.Println("⚠️  Warning: Invalid MAIL_SERVICE set. Only 'smtp' and 'acs' are allowed. Defaulting to 'smtp'.")
		c.MailService = "smtp"
	}
	c.ACSHost = c.getEnv("ACS_HOST", "")
	c.ACSAccessKey = c.getEnv("ACS_ACCESS_KEY", "")
	c.MockSendmail = (c.getEnv("MOCK_SENDMAIL", "0") == "1")
	c.InitOrgName = c.getEnv("INIT_ORG_NAME", "Sample Company")
	c.InitOrgUser = c.getEnv("INIT_ORG_USER", "admin")
	c.InitOrgPass = c.getEnv("INIT_ORG_PASS", "Sea!surf1ng")
	c.InitOrgLanguage = c.getEnv("INIT_ORG_LANGUAGE", "en")
	if !c.IsValidLanguageCode(c.InitOrgLanguage) {
		log.Println("⚠️  Warning: Invalid INIT_ORG_LANGUAGE set. Defaulting to 'en'.")
		c.InitOrgLanguage = "en"
	}
	c.InitOrgDomain = c.getEnv("INIT_ORG_DOMAIN", "localhost")
	c.FeatureFlags = c.parseFeatureFlags(c.getEnv("FEATURE_FLAGS", ""))
	c.AllowOrgDelete = slices.Contains(c.FeatureFlags, "ALLOW_ORG_DELETE")
	c.LoginProtectionMaxFails = c.getEnvInt("LOGIN_PROTECTION_MAX_FAILS", 10)
	c.LoginProtectionSlidingWindowSeconds = c.getEnvInt("LOGIN_PROTECTION_SLIDING_WINDOW_SECONDS", 600)
	c.LoginProtectionBanMinutes = c.getEnvInt("LOGIN_PROTECTION_BAN_MINUTES", 5)
	c.AuthEventRetentionDays = c.getEnvInt("AUTH_EVENT_RETENTION_DAYS", 14)
	c.CryptKey = c.getEnv("CRYPT_KEY", "")
	if c.CryptKey == "" || len(c.CryptKey) != 32 {
		log.Fatalln("Error: No valid CRYPT_KEY set. CRYPT_KEY needs to be set to a 32 bytes long random string.")
	}
	pwd, _ := os.Getwd()
	c.FilesystemBasePath = c.getEnv("FILESYSTEM_BASE_PATH", pwd)
	c.Plugins = c.parsePluginsConfig(c.getEnv("PLUGINS_CONFIG", ""))
	c.HostAPIListenAddr = c.getEnv("HOSTAPI_LISTEN_ADDR", "0.0.0.0:50052")
	c.HostAPIToken = c.getEnv("HOSTAPI_TOKEN", "")
	if len(c.Plugins) > 0 && c.HostAPIToken == "" {
		log.Println("⚠️  Warning: PLUGINS_CONFIG is set but HOSTAPI_TOKEN is empty - the HostAPI gRPC listener will accept an empty token from any caller that can reach it. Set HOSTAPI_TOKEN to a random secret shared with your plugin(s).")
	}
	c.PluginCallTimeout = time.Duration(c.getEnvInt("PLUGIN_CALL_TIMEOUT_SECONDS", 30)) * time.Second
	c.PluginMaxMsgSize = c.getEnvInt("PLUGIN_MAX_MSG_SIZE", 16<<20)
	c.PublicScheme = c.getEnv("PUBLIC_SCHEME", "https")
	c.PublicPort = c.getEnvInt("PUBLIC_PORT", 443)
	c.CacheType = c.getEnv("CACHE_TYPE", "default")
	if c.CacheType != "valkey" && c.CacheType != "default" {
		log.Println("⚠️  Warning: Invalid CACHE_TYPE set. Only 'valkey' and 'default' are allowed. Defaulting to 'default'.")
		c.CacheType = "default"
	}
	c.ValkeyHosts = strings.Split(c.getEnv("VALKEY_HOSTS", "127.0.0.1:6379"), ",")
	c.ValkeyUsername = c.getEnv("VALKEY_USERNAME", "default")
	c.ValkeyPassword = c.getEnv("VALKEY_PASSWORD", "")
	c.DNSServer = c.getEnv("DNS_SERVER", "")
	if c.DNSServer != "" {
		if !strings.ContainsRune(c.DNSServer, ':') {
			c.DNSServer += ":53" // Default DNS port
		}
	}
	c.DisablePasswordLogin = (c.getEnv("DISABLE_PASSWORD_LOGIN", "0") == "1")
	c.CORSOrigins = strings.Split(c.getEnv("CORS_ORIGINS", ""), ",")
	if len(c.CORSOrigins) == 1 && c.CORSOrigins[0] == "" {
		c.CORSOrigins = []string{}
	}
	if c.Development && !slices.Contains(c.CORSOrigins, "http://localhost:3000") {
		c.CORSOrigins = append(c.CORSOrigins, "http://localhost:3000")
	}
	c.RateLimit = c.getEnvInt("RATE_LIMIT", 250)
	c.RateLimitPeriod = c.getEnv("RATE_LIMIT_PERIOD", "1-M")
	rxRateLimitPeriod := regexp.MustCompile(`^[0-9]+\-[SMHD]$`)
	if !rxRateLimitPeriod.MatchString(c.RateLimitPeriod) {
		log.Println("⚠️  Warning: Invalid RATE_LIMIT_PERIOD set. Must be in format '<number>-<S|M|H|D>'. Defaulting to '1-M'.")
		c.RateLimitPeriod = "1-M"
	}
	c.MaxSessionsPerUser = c.getEnvInt("MAX_SESSIONS_PER_USER", 10)
	if c.MaxSessionsPerUser < 1 {
		log.Println("⚠️  Warning: MAX_SESSIONS_PER_USER must be at least 1. Defaulting to 10.")
		c.MaxSessionsPerUser = 10
	}
	c.WebAuthnRPDisplayName = c.getEnv("WEBAUTHN_RP_DISPLAY_NAME", "Seatsurfing")
	c.MaxPasskeysPerUser = c.getEnvInt("MAX_PASSKEYS_PER_USER", 10)
	if c.MaxPasskeysPerUser < 1 {
		log.Println("⚠️  Warning: MAX_PASSKEYS_PER_USER must be at least 1. Defaulting to 10.")
		c.MaxPasskeysPerUser = 10
	}
	c.DisableVersionCheck = (c.getEnv("DISABLE_VERSION_CHECK", "0") == "1")
	c.DisableAnonymousUsageStats = (c.getEnv("DISABLE_ANONYMOUS_USAGE_STATS", "0") == "1")
	c.DisableInstallIDExposure = (c.getEnv("DISABLE_INSTALL_ID_EXPOSURE", "0") == "1")
	c.DomainVerification = slices.Contains(c.FeatureFlags, "DOMAIN_VERIFICATION")
	c.BlockPrivateOutbound = slices.Contains(c.FeatureFlags, "BLOCK_PRIVATE_OUTBOUND")
	allowPrivateOutbound := slices.Contains(c.FeatureFlags, "ALLOW_PRIVATE_OUTBOUND")
	if c.BlockPrivateOutbound && allowPrivateOutbound {
		log.Println("⚠️  Warning: Both BLOCK_PRIVATE_OUTBOUND and ALLOW_PRIVATE_OUTBOUND are set in FEATURE_FLAGS. BLOCK_PRIVATE_OUTBOUND takes precedence.")
	} else if !c.BlockPrivateOutbound && !allowPrivateOutbound {
		log.Println("⚠️  Warning: Outgoing requests to private, loopback and link-local addresses (e.g. OAuth endpoints, CalDAV servers) will be blocked by default in a future version. Set FEATURE_FLAGS=ALLOW_PRIVATE_OUTBOUND to keep allowing them, or FEATURE_FLAGS=BLOCK_PRIVATE_OUTBOUND to block them now.")
	}

	// Check deprecated environment variables
	if c.getEnv("ALLOW_ORG_DELETE", "0") == "1" {
		log.Println("⚠️  Warning: ALLOW_ORG_DELETE is deprecated. Use FEATURE_FLAGS=ALLOW_ORG_DELETE instead.")
		c.AllowOrgDelete = true
	}
}

// parsePluginsConfig parses the PLUGINS_CONFIG env var, a JSON array of
// RemotePluginConfig entries, e.g.:
//
//	[{"name":"subscription","address":"subscription-plugin:50051","token":"<secret>","tls":false}]
//
// A single env var supports an arbitrary-length list of plugins - unset or
// empty means zero plugins loaded, which is a non-fatal, valid state.
func (c *Config) parsePluginsConfig(raw string) []RemotePluginConfig {
	if raw == "" {
		return nil
	}
	var plugins []RemotePluginConfig
	if err := json.Unmarshal([]byte(raw), &plugins); err != nil {
		log.Fatalln("Error: Could not parse PLUGINS_CONFIG as JSON:", err)
	}
	return plugins
}

var validFeatureFlags = []string{"ALLOW_ORG_DELETE", "DOMAIN_VERIFICATION", "BLOCK_PRIVATE_OUTBOUND", "ALLOW_PRIVATE_OUTBOUND"}

func (c *Config) parseFeatureFlags(raw string) []string {
	var flags []string
	for _, flag := range strings.Split(raw, ",") {
		flag = strings.ToUpper(strings.TrimSpace(flag))
		if flag == "" {
			continue
		}
		if !slices.Contains(validFeatureFlags, flag) {
			log.Println("⚠️  Warning: Unknown feature flag '" + flag + "' in FEATURE_FLAGS, ignoring.")
			continue
		}
		flags = append(flags, flag)
	}
	return flags
}

func (c *Config) loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode([]byte(pemBytes))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

func (c *Config) loadPublicKey(path string) (*rsa.PublicKey, error) {
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode([]byte(pemBytes))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	switch pub := pub.(type) {
	case *rsa.PublicKey:
		return pub, nil
	default:
		return nil, errors.New("key type is not RSA")
	}
}

// SupportedMailLanguages lists the language codes e-mail templates are
// available in. Each code maps to a sub-directory of res/ holding the
// templates for that language. The codes are the base languages of the UI
// locales (ui/i18n), with regional variants collapsed (en-GB/en-US -> en,
// fr-CA -> fr) except zh-TW, which keeps its full locale code.
var SupportedMailLanguages = []string{
	"de", "en", "es", "et", "fi", "fr", "he", "hu", "it", "nl", "pl", "pt", "ro", "zh-TW",
}

// rtlMailLanguages lists mail languages written right-to-left.
var rtlMailLanguages = []string{"he"}

// MapToMailLanguage maps an arbitrary locale (e.g. a UI locale like "en-GB",
// "fr-CA" or "de-CH") to a supported mail language code. It returns ""
// for locales that cannot be mapped.
func MapToMailLanguage(locale string) string {
	normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(locale), "_", "-"))
	if normalized == "" {
		return ""
	}
	for _, code := range SupportedMailLanguages {
		if strings.ToLower(code) == normalized {
			return code
		}
	}
	base := normalized
	if i := strings.Index(base, "-"); i >= 0 {
		base = base[:i]
	}
	for _, code := range SupportedMailLanguages {
		if strings.ToLower(code) == base {
			return code
		}
	}
	return ""
}

// IsValidMailLanguageCode reports whether the given code is a supported
// mail language (exact match, case-sensitive).
func IsValidMailLanguageCode(code string) bool {
	return slices.Contains(SupportedMailLanguages, code)
}

// IsRTLMailLanguage reports whether the given mail language is written
// right-to-left.
func IsRTLMailLanguage(code string) bool {
	return slices.Contains(rtlMailLanguages, code)
}

func (c *Config) IsValidLanguageCode(isoLanguageCode string) bool {
	return IsValidMailLanguageCode(isoLanguageCode)
}

func (c *Config) getEnv(key, defaultValue string) string {
	res := os.Getenv(key)
	if res == "" {
		return defaultValue
	}
	return res
}

func (c *Config) getEnvInt(key string, defaultValue int) int {
	val, err := strconv.Atoi(c.getEnv(key, strconv.Itoa(defaultValue)))
	if err != nil {
		log.Fatal("Could not parse " + key + " to int")
	}
	return val
}
