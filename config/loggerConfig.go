package config

type LogConfig struct {
	level  int
	format string
}

func (l *LogConfig) GetLevel() int {
	var out int
	if l == nil {
		return out
	}
	return l.level
}

func (l *LogConfig) SetLevel(value int) {
	if l == nil {
		return
	}
	l.level = value
}

func (l *LogConfig) GetFormat() string {
	var out string
	if l == nil {
		return out
	}
	return l.format
}

func (l *LogConfig) SetFormat(value string) {
	if l == nil {
		return
	}
	l.format = value
}

func NewLogConfig() *LogConfig {
	return &LogConfig{
		level:  getInt("LOG_LEVEL", 0),
		format: getString("LOG_FORMAT", "json"),
	}
}
