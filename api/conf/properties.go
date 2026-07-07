package conf

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var propertiesMap map[string]string = make(map[string]string)

func ParsePropertiesFile() {
	file, err := os.Open("application.properties")

	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := scanner.Text()

		if err = scanner.Err(); err != nil {
			panic(err)
		}

		lineSplitResult := strings.SplitN(line, "=", 2)

		if len(lineSplitResult) != 2 {
			panic(fmt.Errorf("invalid property declaration at line %d: %s", lineNumber, line))
		}

		propertiesMap[lineSplitResult[0]] = lineSplitResult[1]
	}
}

func GetPropertyString(key string) (string, error) {

	value, isPresent := propertiesMap[key]

	if !isPresent {
		return "", fmt.Errorf("%s not found", key)
	}

	return value, nil
}

func GetPropertyInt32(key string) (int32, error) {
	val, ok := propertiesMap[key]
	if !ok {
		return 0, fmt.Errorf("%s not found", key)
	}

	parsed, err := strconv.ParseInt(val, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(parsed), nil
}

func GetPropertyInt64(key string) (int64, error) {
	val, ok := propertiesMap[key]
	if !ok {
		return 0, fmt.Errorf("%s not found", key)
	}

	return strconv.ParseInt(val, 10, 64)
}

func GetPropertyFloat64(key string) (float64, error) {
	val, ok := propertiesMap[key]
	if !ok {
		return 0, fmt.Errorf("%s not found", key)
	}

	return strconv.ParseFloat(val, 64)
}

func GetPropertyBool(key string) (bool, error) {
	val, ok := propertiesMap[key]
	if !ok {
		return false, fmt.Errorf("%s not found", key)
	}

	return strconv.ParseBool(val)
}
