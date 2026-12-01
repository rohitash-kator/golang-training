package calculations

import "errors"

func Divide(a float64, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("Zero division Error")
	}

	return a / b, nil
}
