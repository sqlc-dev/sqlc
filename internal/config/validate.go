package config

import "fmt"

func Validate(c *Config) error {
	for _, sql := range c.SQL {
		if sql.Database != nil {
			if sql.Database.URI == "" && !sql.Database.Managed {
				return ErrInvalidDatabase
			}
		}
		if sql.Analyzer.UseLegacyAnalyzer {
			switch sql.Engine {
			case EnginePostgreSQL, EngineMySQL, EngineSQLite:
			default:
				return fmt.Errorf("analyzer.use_legacy_analyzer: the %s engine has no legacy analyzer", sql.Engine)
			}
		}
	}
	return nil
}
