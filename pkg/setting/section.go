package setting

type Config struct {
	Server          ServerSetting         `mapstructure:"server"`
	Service         ServiceSetting        `mapstructure:"service"`
	Sso             SsoSetting            `mapstructure:"sso"`
	Logger          LogSetting            `mapstructure:"logger"`
	Security        SecuritySetting       `mapstructure:"security"`
	RabbitMQ        RabbitMQConfig        `mapstructure:"rabbitmq" json:"rabbitmq" yaml:"rabbitmq"`
	Cronjob         CronjobSetting        `mapstructure:"cronjob"`
	TokenValidation TokenValidationConfig `mapstructure:"token_validation"`
	Redis           RedisSetting          `mapstructure:"redis"`
	Exchange        ExchangeSetting       `mapstructure:"exchange"`
	Queue           QueueSetting          `mapstructure:"queue"`
	MongoDB         MongoDBSetting        `mapstructure:"mongodb"`
	Nats            NatsSetting           `mapstructure:"nats"`
	Web3Storage     Web3StorageSetting    `mapstructure:"web3_storage"`
	Directus        DirectusSetting       `mapstructure:"directus"`
	PeerTube        PeerTubeSetting       `mapstructure:"peertube"`
	BasicAuth       BasicAuthSetting      `mapstructure:"basic_auth"`
	Crawler         CrawlerSetting        `mapstructure:"crawler"`
	ShortLink       ShortLinkSetting      `mapstructure:"short_link"`
}

type ShortLinkSetting struct {
	ApiKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
	Domain  string `mapstructure:"domain"`
}

type R2Setting struct {
	Bucket          string `mapstructure:"bucket"`
	Token           string `mapstructure:"token"`
	AccessKeyId     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	Url             string `mapstructure:"url"`
	Public          string `mapstructure:"public"`
}

type BasicAuthSetting struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type PeerTubeSetting struct {
	BaseURL  string `mapstructure:"base_url"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type CrawlerSetting struct {
	BaseURL string `mapstructure:"base_url"`
}

type DirectusSetting struct {
	Url         string `mapstructure:"url"`
	AccessToken string `mapstructure:"access_token"`
}

type NatsSetting struct {
	URL string `mapstructure:"url"`
}

type SsoSetting struct {
	ClientID string `mapstructure:"client_id"`
	ApiKey   string `mapstructure:"api_key"`
}
type ServiceSetting struct {
	GatewayUrl               string    `mapstructure:"gateway_url"`
	AppURL                   string    `mapstructure:"app_url"`
	AvatarURL                string    `mapstructure:"avatar_url"`
	BasicAuthNotification    string    `mapstructure:"basic_auth_notification"`
	BasicAuthUser            string    `mapstructure:"basic_auth_user"`
	VideoTrackingEventGw     string    `mapstructure:"video_tracking_event_gw"`
	VideoTrackingEventApiKey string    `mapstructure:"video_tracking_event_api_key"`
	R2                       R2Setting `mapstructure:"r2"`
}
type MongoDBSetting struct {
	URI    string `mapstructure:"uri"`
	DBName string `mapstructure:"db_name"`
}

type RedisSetting struct {
	URL                string `mapstructure:"url"`
	PoolSize           int    `mapstructure:"pool_size"`
	Password           string `mapstructure:"password"`
	DB                 int    `mapstructure:"db"`
	Host               string `mapstructure:"host"`
	Port               int    `mapstructure:"port"`
	Sentinel1          string `mapstructure:"sentinel_1"`
	Sentinel2          string `mapstructure:"sentinel_2"`
	Sentinel3          string `mapstructure:"sentinel_3"`
	SentinelPassword   string `mapstructure:"sentinel_password"`
	SentinelDB         int    `mapstructure:"sentinel_db"`
	SentinelMasterName string `mapstructure:"sentinel_master_name"`
}

type ServerSetting struct {
	Port         string `mapstructure:"port"`
	ReadTimeout  string `mapstructure:"read_timeout"`
	WriteTimeout string `mapstructure:"write_timeout"`
	Mode         string `mapstructure:"mode"`
	Name         string `mapstructure:"name"`
}

type PostgresSetting struct {
	Host            string `mapstructure:"host"`
	Port            string `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"db_name"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
	TimeZone        string `mapstructure:"time_zone"`
}

type LogSetting struct {
	Level      string `mapstructure:"level"`
	Output     string `mapstructure:"output"`
	Filename   string `mapstructure:"filename"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

type SecuritySetting struct {
	CryptoKeys CryptoKeysSetting `mapstructure:"crypto_keys"`
	Jwt        JwtSetting        `mapstructure:"jwt"`
}

type CryptoKeysSetting struct {
	Asymmetric AsymmetricSetting `mapstructure:"asymmetric"`
	Symmetric  SymmetricSetting  `mapstructure:"symmetric"`
}

type JwtSetting struct {
	Secret       string `mapstructure:"jwt_secret"`
	AtExpiration string `mapstructure:"jwt_expiration"`
	RtExpiration string `mapstructure:"jwt_refresh_token_expiration"`
}

type AsymmetricSetting struct {
	PrivKey      string `mapstructure:"priv_key"`
	SenderPubKey string `mapstructure:"sender_pub_key"`
	PubKey       string `mapstructure:"pub_key"`
}

type SymmetricSetting struct {
	AESKey string `mapstructure:"aes_key"`
}

type RabbitMQConfig struct {
	Host     string `mapstructure:"host" json:"host" yaml:"host"`
	Port     int    `mapstructure:"port" json:"port" yaml:"port"`
	User     string `mapstructure:"user" json:"user" yaml:"user"`
	Password string `mapstructure:"password" json:"password" yaml:"password"`
	VHost    string `mapstructure:"vhost" json:"vhost" yaml:"vhost"`
}

type CronjobSetting struct {
	CronExecuteInterest string `mapstructure:"cron_execute_interest"`
}

type TokenValidationConfig struct {
	ClientID string `mapstructure:"client_id"`
	URL      string `mapstructure:"url"`
	XApiKey  string `mapstructure:"x_api_key"`
}

type ExchangeSetting struct {
	Test string `mapstructure:"test"`
}

type QueueSetting struct {
	Test string `mapstructure:"test"`
}

type Web3StorageSetting struct {
	Token   string `mapstructure:"token"`
	GroupID string `mapstructure:"group_id"`
}
