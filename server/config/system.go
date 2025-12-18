package config

// System struct for system configuration settings.
type System struct {
	Env           string `mapstructure:"env" json:"env" yaml:"env"`                // Environment value
	DbType        string `mapstructure:"db-type" json:"db-type" yaml:"db-type"`    // Database type: mysql(default)|sqlite|sqlserver|postgresql
	OssType       string `mapstructure:"oss-type" json:"oss-type" yaml:"oss-type"` // OSS type
	RouterPrefix  string `mapstructure:"router-prefix" json:"router-prefix" yaml:"router-prefix"`
	Cookie        string `mapstructure:"cookie" json:"cookie" yaml:"cookie"`
	Addr          int    `mapstructure:"addr" json:"addr" yaml:"addr"`                               // Port number
	LimitCountIP  int    `mapstructure:"iplimit-count" json:"iplimit-count" yaml:"iplimit-count"`    // IP limit count
	LimitTimeIP   int    `mapstructure:"iplimit-time" json:"iplimit-time" yaml:"iplimit-time"`       // IP limit time in seconds
	UseMultipoint bool   `mapstructure:"use-multipoint" json:"use-multipoint" yaml:"use-multipoint"` // Enable multi-point login interception
	UseRedis      bool   `mapstructure:"use-redis" json:"use-redis" yaml:"use-redis"`                // Use Redis
	UseMongo      bool   `mapstructure:"use-mongo" json:"use-mongo" yaml:"use-mongo"`                // Use MongoDB (Note: The comment in the original code mentioned "use redis" again, which seems to be an oversight. It should be "Use MongoDB".)
}
