# gradeavg-cli

Weighted grade averages from CSV rows, with weights loaded from a JSON file or URL.

## Quick start

```
go install github.com/wxotch64/gradeavg-cli@latest
gradeavg grades.csv --weights weights.json
```

`grades.csv` needs three columns. Order does not matter, but the names must be student, assignment, and score.

```csv
student,assignment,score
ada,quiz,80
ada,exam,90
lin,quiz,100
```

`weights.json` maps each assignment to a positive weight.

```json
{
  "quiz": 1,
  "exam": 3
}
```

## Flags

| Flag | Value | Required | Notes |
| --- | --- | --- | --- |
| `--weights` | path or URL | yes | JSON object of assignment weights |
| `--csv` | none | no | Print CSV instead of a table |
| `--help` | none | no | Show usage |

The weights source can be a local file or an `http://` / `https://` URL. The client has a 10 second timeout and reads at most 1 MiB.

## Sample output

```
student average weight
ada 87.50 4.00
lin 100.00 1.00
```

With `--csv`:

```csv
student,average,weight
ada,87.50,4.00
lin,100.00,1.00
```

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | grades were calculated |
| 1 | file, JSON, CSV, or average error |
| 2 | bad command line usage |

## Development

```
go test ./...
go vet ./...
```

The project uses only the Go standard library.
