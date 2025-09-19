package config

type HasuraConfig struct {
	Endpoint    string `mapstructure:"endpoint"`
	AdminSecret string `mapstructure:"admin_secret"`
}

type MinioConfig struct {
	Endpoint        string `mapstructure:"endpoint"`
	ConsoleEndpoint string `mapstructure:"console_endpoint"`
	AccessKey       string `mapstructure:"access_key"`
	SecretKey       string `mapstructure:"secret_key"`
}

type ApiConfig struct {
	Port int `mapstructure:"port"`
}

type OAuthConfig struct {
	ClientID     string   `mapstructure:"client_id"`
	ClientSecret string   `mapstructure:"client_secret"`
	TenantID     string   `mapstructure:"tenant_id"`
	RedirectURL  string   `mapstructure:"redirect_url"`
	Scopes       []string `mapstructure:"scopes"`
}

type GraderConfig struct {
	NumWorkers int `mapstructure:"num_workers"`
}

type AIConfig struct {
	APIKey  string `mapstructure:"api_key"`
	BaseURL string `mapstructure:"base_url"`
}

type Config struct {
	Hasura HasuraConfig `mapstructure:"hasura"`
	Minio  MinioConfig  `mapstructure:"minio"`
	Api    ApiConfig    `mapstructure:"api"`
	OAuth  OAuthConfig  `mapstructure:"oauth"`
	Grader GraderConfig `mapstructure:"grader"`
	AI     AIConfig     `mapstructure:"ai"`
}
