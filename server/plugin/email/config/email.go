package config

// Email configuration for email service
type Email struct {
	To       string `mapstructure:"to" json:"to" yaml:"to"`                   // Recipients: Multiple recipients should be separated by commas, e.g., a@qq.com, b@qq.com. In production, use this as a parameter.
	From     string `mapstructure:"from" json:"from" yaml:"from"`             // Sender: Your email address for sending emails.
	Host     string `mapstructure:"host" json:"host" yaml:"host"`             // Server Host: For example, smtp.qq.com. Check the SMTP protocol of the email service you want to use.
	Secret   string `mapstructure:"secret" json:"secret" yaml:"secret"`       // Secret: The secret key for login. It's better not to use your email password. Apply for a login key from your email's SMTP service.
	Nickname string `mapstructure:"nickname" json:"nickname" yaml:"nickname"` // Nickname: The sender's nickname, usually your own email.
	Port     int    `mapstructure:"port" json:"port" yaml:"port"`             // Port: Check the SMTP protocol of the email service you want to use. Commonly used ports are 465.
	IsSSL    bool   `mapstructure:"is-ssl" json:"isSSL" yaml:"is-ssl"`        // SSL: Whether to enable SSL.
}
