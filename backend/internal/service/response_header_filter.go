package service

import (
	"github.com/LiberSeek/BOFT-CE/internal/config"
	"github.com/LiberSeek/BOFT-CE/internal/util/responseheaders"
)

func compileResponseHeaderFilter(cfg *config.Config) *responseheaders.CompiledHeaderFilter {
	if cfg == nil {
		return nil
	}
	return responseheaders.CompileHeaderFilter(cfg.Security.ResponseHeaders)
}
