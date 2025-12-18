package config

type Captcha struct {
	KeyLong            int `mapstructure:"key-long" json:"key-long" yaml:"key-long"`                                     // The length of the captcha key
	ImgWidth           int `mapstructure:"img-width" json:"img-width" yaml:"img-width"`                                  // The width of the captcha image
	ImgHeight          int `mapstructure:"img-height" json:"img-height" yaml:"img-height"`                               // The height of the captcha image
	OpenCaptcha        int `mapstructure:"open-captcha" json:"open-captcha" yaml:"open-captcha"`                         // Enable anti-brushing captcha after this number of failed attempts; 0 means a captcha is required for every login, other numbers represent the number of failed attempts before a captcha is required, e.g., 3 means a captcha is shown after three failed attempts
	OpenCaptchaTimeOut int `mapstructure:"open-captcha-timeout" json:"open-captcha-timeout" yaml:"open-captcha-timeout"` // The timeout period for anti-brushing captcha, in seconds
}
