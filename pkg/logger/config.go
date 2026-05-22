package logger

type FileConfig struct {
	Name    string `yaml:"name" env:"LOG_FILE_NAME" env-required:"true"`
	Size    int64  `yaml:"size" env:"LOG_FILE_SIZE" env-default:"134_217_728"` // 128 MiB
	Backups int    `yaml:"backups" env:"LOG_FILE_BACKUPS" env-default:"7"`     // number of old log files to retain. 0 means to retain all old log files.

	// AsyncWriter
	ChannelSize uint `yaml:"channel_size" env:"LOG_FILE_CHANNEL_SIZE" env-default:"4096"` // size of the channel for async writing
	Discard     bool `yaml:"discard" env:"LOG_FILE_DISCARD" env-default:"true"`           // whether to discard log entries when the channel is full. If false, log entries will be blocked until there is space in the channel.
}

type Config struct {
	Level      string     `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
	Caller     int        `yaml:"caller" env:"LOG_CALLER" env-default:"0"` // whether to add source code information (file and line number) to log entries. 0 disables this feature, and any positive integer enables it with the specified call depth.
	FileConfig FileConfig `yaml:",inline"`
}
