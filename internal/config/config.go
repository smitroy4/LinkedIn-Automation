package config

type Config struct {
	App     AppConfig     `yaml:"app"`
	Browser BrowserConfig `yaml:"browser"`
}

type AppConfig struct {
	Name        string `yaml:"name"`
	Environment string `yaml:"environment"`
}

type BrowserConfig struct {
	Headless     bool `yaml:"headless"`
	SlowMotionMs int  `yaml:"slow_motion_ms"`
}
