package config

type dbConfig struct {
	url string
}

func (d *dbConfig) GetUrl() string {
	var out string
	if d == nil {
		return out
	}
	return d.url
}

func (d *dbConfig) SetUrl(value string) {
	if d == nil {
		return
	}
	d.url = value
}

func NewDBConfig() dbConfig {
	return dbConfig{
		url: getString("DB_URL", ":80"),
	}
}
