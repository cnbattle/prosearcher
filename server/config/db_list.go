package config

// DsnProvider interface for providing a data source name (DSN) string.
type DsnProvider interface {
	Dsn() string
}

// SpecializedDB can be flattened into the upper layer to keep the structure of the config file the same.
// See playground: https://go.dev/play/p/KIcuhqEoxmY

// GeneralDB is also used as is by Pgsql and Mysql.
type GeneralDB struct {
	Prefix       string `mapstructure:"prefix" json:"prefix" yaml:"prefix"`       // Prefix for the database
	Port         string `mapstructure:"port" json:"port" yaml:"port"`             // Port for the database server
	Config       string `mapstructure:"config" json:"config" yaml:"config"`       // Advanced configuration
	Dbname       string `mapstructure:"db-name" json:"db-name" yaml:"db-name"`    // Database name
	Username     string `mapstructure:"username" json:"username" yaml:"username"` // Database username
	Password     string `mapstructure:"password" json:"password" yaml:"password"` // Database password
	Path         string `mapstructure:"path" json:"path" yaml:"path"`
	Engine       string `mapstructure:"engine" json:"engine" yaml:"engine" default:"InnoDB"`        // Database engine, default is InnoDB
	LogMode      string `mapstructure:"log-mode" json:"log-mode" yaml:"log-mode"`                   // Whether to enable Gorm global logging
	MaxIdleConns int    `mapstructure:"max-idle-conns" json:"max-idle-conns" yaml:"max-idle-conns"` // Maximum number of idle connections
	MaxOpenConns int    `mapstructure:"max-open-conns" json:"max-open-conns" yaml:"max-open-conns"` // Maximum number of open connections to the database
	Singular     bool   `mapstructure:"singular" json:"singular" yaml:"singular"`                   // Whether to enable global disable of pluralization, true means enabled
	LogZap       bool   `mapstructure:"log-zap" json:"log-zap" yaml:"log-zap"`                      // Whether to write logs to a file through zap
}

// SpecializedDB includes a type, an alias name, and the GeneralDB struct, with its fields flattened into this struct.
type SpecializedDB struct {
	Type      string                                  `mapstructure:"type" json:"type" yaml:"type"`                   // Type of the database
	AliasName string                                  `mapstructure:"alias-name" json:"alias-name" yaml:"alias-name"` // Alias name for the database
	GeneralDB `yaml:",inline" mapstructure:",squash"` // GeneralDB fields are inlined and flattened
	Disable   bool                                    `mapstructure:"disable" json:"disable" yaml:"disable"` // Whether to disable this database configuration
}
