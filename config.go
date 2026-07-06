package shield

import "github.com/coderianx/shield/logger"

type Config struct {
	Listen   string
	Upstream string

	Logger logger.Config
}
