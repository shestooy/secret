package config

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ServerEndPoint string
	LogLevel       string
	FilePath       string
	PathToHTML     string
	PathToStatic   string
}

func (cfg *Config) String() string {
	var sb strings.Builder
	sb.WriteString("Server Configuration:\n")
	sb.WriteString(fmt.Sprintf("  ServerEndPoint: %s\n", cfg.ServerEndPoint))
	sb.WriteString(fmt.Sprintf("  LogLevel:       %s\n", cfg.LogLevel))
	sb.WriteString(fmt.Sprintf("  FilePath:       %s\n", cfg.FilePath))
	sb.WriteString(fmt.Sprintf("  PathToHTML:     %s\n", cfg.PathToHTML))
	sb.WriteString(fmt.Sprintf("  PathToStatic:   %s\n", cfg.PathToStatic))

	return sb.String()
}

func GetServerCfg() *Config {
	cfg := &Config{}
	flag.StringVar(&cfg.ServerEndPoint, "a", "localhost:8081", "address and port to run server")
	flag.StringVar(&cfg.LogLevel, "l", "info", "log level")
	flag.StringVar(&cfg.FilePath, "f", "./app/pkg/dataset.csv", "path to file")
	flag.StringVar(&cfg.PathToHTML, "h", "./static/html/index.html", "path to HTML file")
	flag.StringVar(&cfg.PathToStatic, "s", "./static", "path to static files")
	flag.Parse()

	if envServerEndPoint := os.Getenv("ADDRESS"); envServerEndPoint != "" {
		cfg.ServerEndPoint = envServerEndPoint
	}
	if envFlagLogLevel := os.Getenv("LOG_LEVEL"); envFlagLogLevel != "" {
		cfg.LogLevel = envFlagLogLevel
	}
	if envFilePath := os.Getenv("FILE_PATH"); envFilePath != "" {
		cfg.FilePath = envFilePath
	}
	if PathToHTML := os.Getenv("PATH_TO_HTML"); PathToHTML != "" {
		cfg.PathToHTML = PathToHTML
	}
	if envPathToStatic := os.Getenv("PATH_TO_STATIC"); envPathToStatic != "" {
		cfg.PathToStatic = envPathToStatic
	}

	return cfg
}
