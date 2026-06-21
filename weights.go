package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

func LoadWeights(source string) (map[string]float64, error) {
	if strings.TrimSpace(source) == "" {
		return nil, errors.New("weights source is empty")
	}

	var data []byte
	var err error
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		var response *http.Response
		response, err = httpClient.Get(source)
		if err != nil {
			return nil, fmt.Errorf("fetch weights: %w", err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("fetch weights: status %s", response.Status)
		}
		data, err = io.ReadAll(io.LimitReader(response.Body, 1<<20))
		if err != nil {
			return nil, fmt.Errorf("read weights: %w", err)
		}
	} else {
		data, err = os.ReadFile(source)
		if err != nil {
			return nil, fmt.Errorf("read weights: %w", err)
		}
	}
	return ParseWeights(data)
}

func ParseWeights(data []byte) (map[string]float64, error) {
	var weights map[string]float64
	if err := json.Unmarshal(data, &weights); err != nil {
		return nil, fmt.Errorf("decode weights: %w", err)
	}
	if len(weights) == 0 {
		return nil, errors.New("weights object is empty")
	}
	for assignment, weight := range weights {
		if strings.TrimSpace(assignment) == "" {
			return nil, errors.New("assignment name is empty")
		}
		if weight <= 0 {
			return nil, fmt.Errorf("weight for %q must be positive", assignment)
		}
	}
	return weights, nil
}
