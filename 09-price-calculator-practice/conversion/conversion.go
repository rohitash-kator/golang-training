package conversion

import (
	"errors"
	"strconv"
)

func StringsToFloats(strings []string) ([]float64, error) {

	floatValues := make([]float64, len(strings))

	for idx, stringVal := range strings {
		floatPrice, err := strconv.ParseFloat(stringVal, 64)

		if err != nil {

			return nil, errors.New("Failed to convert string to float")
		}

		floatValues[idx] = floatPrice
	}

	return floatValues, nil
}
