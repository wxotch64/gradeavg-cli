package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type GradeRow struct {
	Student    string
	Assignment string
	Score      float64
}

type Result struct {
	Student string
	Average float64
	Credits float64
}

func ReadGrades(r io.Reader) ([]GradeRow, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, errors.New("grades csv is empty")
	}

	header := records[0]
	if len(header) != 3 {
		return nil, fmt.Errorf("header needs 3 columns, got %d", len(header))
	}
	index := map[string]int{}
	for i, name := range header {
		index[strings.ToLower(strings.TrimSpace(name))] = i
	}
	for _, required := range []string{"student", "assignment", "score"} {
		if _, ok := index[required]; !ok {
			return nil, fmt.Errorf("header is missing %s", required)
		}
	}

	rows := make([]GradeRow, 0, len(records)-1)
	for n, record := range records[1:] {
		line := n + 2
		if len(record) != 3 {
			return nil, fmt.Errorf("line %d needs 3 fields, got %d", line, len(record))
		}
		student := strings.TrimSpace(record[index["student"]])
		assignment := strings.TrimSpace(record[index["assignment"]])
		if student == "" || assignment == "" {
			return nil, fmt.Errorf("line %d: student and assignment are required", line)
		}
		score, err := strconv.ParseFloat(strings.TrimSpace(record[index["score"]]), 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: score: %w", line, err)
		}
		if score < 0 || score > 100 {
			return nil, fmt.Errorf("line %d: score %.1f is outside 0..100", line, score)
		}
		rows = append(rows, GradeRow{Student: student, Assignment: assignment, Score: score})
	}
	if len(rows) == 0 {
		return nil, errors.New("grades csv has no data rows")
	}
	return rows, nil
}

func WeightedAverages(rows []GradeRow, weights map[string]float64) ([]Result, error) {
	if len(rows) == 0 {
		return nil, errors.New("no grade rows")
	}
	totals := map[string]float64{}
	credits := map[string]float64{}
	for _, row := range rows {
		weight, ok := weights[row.Assignment]
		if !ok {
			return nil, fmt.Errorf("no weight for assignment %q", row.Assignment)
		}
		if weight <= 0 {
			return nil, fmt.Errorf("weight for %q must be positive", row.Assignment)
		}
		totals[row.Student] += row.Score * weight
		credits[row.Student] += weight
	}

	results := make([]Result, 0, len(totals))
	for student, total := range totals {
		results = append(results, Result{
			Student: student,
			Average: total / credits[student],
			Credits: credits[student],
		})
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Student < results[j].Student
	})
	return results, nil
}

func WriteTable(w io.Writer, results []Result) error {
	if _, err := fmt.Fprintln(w, "student average weight"); err != nil {
		return err
	}
	for _, result := range results {
		if _, err := fmt.Fprintln(w, result.Student, fmt.Sprintf("%.2f", result.Average), fmt.Sprintf("%.2f", result.Credits)); err != nil {
			return err
		}
	}
	return nil
}

func WriteCSV(w io.Writer, results []Result) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"student", "average", "weight"}); err != nil {
		return err
	}
	for _, result := range results {
		record := []string{
			result.Student,
			fmt.Sprintf("%.2f", result.Average),
			fmt.Sprintf("%.2f", result.Credits),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
