// Package sheet turns rows into CSV files that Excel opens in Portuguese.
package sheet

import (
	"encoding/csv"
	"io"
	"iter"
	"strings"

	"go.laravel.com/web"
)

// Download sends rows as a CSV file called name, one at a time.
func Download(name string, header []string, rows iter.Seq2[[]string, error]) *web.Response {
	return web.StreamDownload(name, func(w io.Writer) error {
		// The mark makes Excel read the accents, and in Portuguese it splits columns on ";".
		if _, err := io.WriteString(w, "\ufeff"); err != nil {
			return err
		}
		out := csv.NewWriter(w)
		out.Comma = ';'
		if err := out.Write(header); err != nil {
			return err
		}
		for row, err := range rows {
			if err != nil {
				return err
			}
			for i := range row {
				row[i] = text(row[i])
			}
			if err := out.Write(row); err != nil {
				return err
			}
		}
		out.Flush()

		return out.Error()
	})
}

// text keeps a cell somebody else typed from running as a formula.
func text(cell string) string {
	if cell != "" && strings.ContainsRune("=+-@\t\r", rune(cell[0])) {
		return "'" + cell
	}

	return cell
}
