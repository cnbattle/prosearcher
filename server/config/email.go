package config

// Email configuration struct for email settings.
type Email struct {
	To       string `mapstructure:"to" json:"to" yaml:"to"`                   // Recipients: separate multiple recipients with commas, e.g., a@qq.com, b@qq.com. In formal development, use this as a parameter.
	From     string `mapstructure:"from" json:"from" yaml:"from"`             // Sender: your email address from which you will send emails.
	Host     string `mapstructure:"host" json:"host" yaml:"host"`             // Server address, e.g., smtp.qq.com. Check the SMTP protocol for QQ or the email service you are using.
	Secret   string `mapstructure:"secret" json:"secret" yaml:"secret"`       // Secret: the secret key used for login. It's better not to use your email password; instead, apply for a login key from the email SMTP service.
	Nickname string `mapstructure:"nickname" json:"nickname" yaml:"nickname"` // Nickname: the sender's nickname, usually your own email.
	Port     int    `mapstructure:"port" json:"port" yaml:"port"`             // Port: check the SMTP protocol for QQ or the email service you are using. It is often 465.
	IsSSL    bool   `mapstructure:"is-ssl" json:"is-ssl" yaml:"is-ssl"`       // Is SSL: whether to enable SSL.
}
