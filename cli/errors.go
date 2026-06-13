package cli

import "fmt"

func httpErr(err error) error {
	if err == nil {
		return nil
	}
	return codeError(exitError, fmt.Errorf("dmoj: %w", err))
}
