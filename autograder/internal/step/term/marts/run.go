package marts

import (
	"context"
	"fmt"

	"github.com/sitnikovik/buggles/expect"
	"github.com/sitnikovik/buggles/expect/number"
	"github.com/sitnikovik/buggles/expect/strings"

	"github.com/sitnikovik/abds/autograder/internal/errs"
	"github.com/sitnikovik/abds/autograder/internal/step"
)

// Run reads the engines and the columns of the mart wrappers and checks them against the spec.
//
// It returns an error if a query fails, a wrapper is missing,
// a wrapper is not distributed or a column does not match the spec.
func (s Step) Run(
	ctx context.Context,
	_ step.Variables,
) error {
	engines, err := s.db.Strings(
		ctx,
		"SELECT name, engine FROM system.tables WHERE database = ? AND name IN (?, ?, ?)",
		2,
		s.database,
		Marts[0].Name,
		Marts[1].Name,
		Marts[2].Name,
	)
	if err != nil {
		return fmt.Errorf("read the engines of the marts: %w", err)
	}
	columns, err := s.db.Strings(
		ctx,
		"SELECT table, name, type FROM system.columns WHERE database = ? AND table IN (?, ?, ?) "+
			"ORDER BY table, position",
		3,
		s.database,
		Marts[0].Name,
		Marts[1].Name,
		Marts[2].Name,
	)
	if err != nil {
		return fmt.Errorf("read the columns of the marts: %w", err)
	}
	engineOf := make(map[string]string, len(engines))
	for _, row := range engines {
		engineOf[row[0]] = row[1]
	}
	columnsOf := make(map[string][]Column)
	for _, row := range columns {
		columnsOf[row[0]] = append(
			columnsOf[row[0]],
			Column{Name: row[1], Typ: row[2]},
		)
	}
	checks := make([]error, 0)
	for _, m := range Marts {
		checks = append(
			checks,
			errs.Wrap(
				strings.Equal(engineOf[m.Name], "Distributed"),
				fmt.Sprintf("the engine of the mart %s", m.Name),
			),
			errs.Wrap(
				number.Equal(
					len(columnsOf[m.Name]),
					len(m.Columns),
				),
				fmt.Sprintf("the columns of the mart %s", m.Name),
			),
		)
		for i, c := range m.Columns {
			got := columnsOf[m.Name]
			if i >= len(got) {
				break
			}
			checks = append(
				checks,
				errs.Wrap(
					strings.Equal(got[i].Name, c.Name),
					fmt.Sprintf("the mart %s column %d name", m.Name, i+1),
				),
				errs.Wrap(
					strings.Equal(got[i].Typ, c.Typ),
					fmt.Sprintf("the mart %s column %d type", m.Name, i+1),
				),
			)
		}
	}
	return expect.All(checks[0], checks[1:]...)
}
