package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

var Cfg = &Config{}

type shorturlEntrance struct {
	Protocol string `yaml:"protocol"`
	Host     string `yaml:"host"`
}

type redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type OIDC struct {
	Provider     string `yaml:"provider"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}

type service struct {
	BloomfilterEnable bool   `yaml:"bloomfilter_enable"`
	OriginDomainRegex string `yaml:"origin_domain_regex"`
}

type Config struct {
	MachineID int64            `yaml:"machine_id"`
	MysqlDSN  string           `yaml:"mysql_dsn"`
	PgDSN     string           `yaml:"pg_dsn"`
	Redis     redis            `yaml:"redis"`
	ShortURL  shorturlEntrance `yaml:"shouturl_entrance"`
	OIDC      OIDC             `yaml:"oidc"`
	Service   service          `yaml:"service"`
}

func Init(configPath string) error {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return err
	}
	configBytes, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(configBytes, Cfg)
}
