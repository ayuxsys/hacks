package utils

import (
	"fmt"
)

func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func WrapError(err error, context string) error {
	return fmt.Errorf("%q: %W", context, err)
}
