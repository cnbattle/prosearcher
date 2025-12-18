package config

type LLM struct {
	PPLXSk       string `mapstructure:"pplx-sk" json:"pplx-sk" yaml:"pplx-sk"`
	PPLXProxy    string `mapstructure:"pplx-proxy" json:"pplx-proxy" yaml:"pplx-proxy"`
	OpenaiSk     string `mapstructure:"openai-sk" json:"openai-sk" yaml:"openai-sk"`
	OpenaiProxy  string `mapstructure:"openai-proxy" json:"openai-proxy" yaml:"openai-proxy"`
	SerperApiKey string `mapstructure:"serper-api-key" json:"serper-api-key" yaml:"serper-api-key"`
}
