package config

import (
	"fmt"
)

func (c Config) Validate() error {
	emptyError := func(ctx string) error {
		return fmt.Errorf("empty %s name", ctx)
	}

	switch {
	case c.Table == "":
		return emptyError("table")
	case c.Column == "":
		return emptyError("column")
	case c.ForeignKeyColumn == "":
		return emptyError("forgein key column")
	}

	return nil
}
