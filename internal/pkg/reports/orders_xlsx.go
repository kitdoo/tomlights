package reports

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/kitdoo/tomlights/internal/entities"
)

var orderStatusLabels = map[entities.OrderStatus]string{
	entities.OrderStatusCreated:  "Kreirana",
	entities.OrderStatusFinished: "Završena",
}

var orderColumns = []struct {
	title string
	width float64
}{
	{"Datum", 12}, {"Broj", 14}, {"Status", 12}, {"Kupac", 28},
	{"Stavki", 8}, {"Ukupno (RSD)", 16}, {"Napomena", 32}, {"Proizvodi", 60},
}

// OrdersXLSX writes orders (in the given order) and their sum as one sheet
// "Prodaja": a header row, one row per order and a "Zbir" row. Cells are
// typed values, never formulas, so text from an order cannot run as one.
func OrdersXLSX(w io.Writer, orders []*entities.Order, sum int64) (err error) {
	f := excelize.NewFile()
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	const sheet = "Prodaja"
	if err = f.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return err
	}
	date, err := f.NewStyle(&excelize.Style{CustomNumFmt: ptr("dd.mm.yyyy")})
	if err != nil {
		return err
	}
	money, err := f.NewStyle(&excelize.Style{CustomNumFmt: ptr("#,##0.00")})
	if err != nil {
		return err
	}
	moneyBold, err := f.NewStyle(&excelize.Style{CustomNumFmt: ptr("#,##0.00"), Font: &excelize.Font{Bold: true}})
	if err != nil {
		return err
	}

	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return err
	}
	for i, c := range orderColumns {
		if err = sw.SetColWidth(i+1, i+1, c.width); err != nil {
			return err
		}
	}
	if err = sw.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	header := make([]any, len(orderColumns))
	for i, c := range orderColumns {
		header[i] = excelize.Cell{Value: c.title, StyleID: bold}
	}
	if err = sw.SetRow("A1", header); err != nil {
		return err
	}

	row := 2
	for _, o := range orders {
		var count int64
		products := make([]string, len(o.Items))
		for i, it := range o.Items {
			count += it.Quantity
			products[i] = fmt.Sprintf("%s x%d", it.ProductName, it.Quantity)
		}
		cells := []any{
			excelize.Cell{Value: businessDay(o.OrderedAt), StyleID: date},
			o.Number,
			orderStatusLabels[o.Status],
			o.Customer,
			count,
			excelize.Cell{Value: float64(o.TotalAmount) / paraPerRSD, StyleID: money},
			o.Note,
			strings.Join(products, ", "),
		}
		if err = sw.SetRow(rowRef(row), cells); err != nil {
			return err
		}
		row++
	}
	total := []any{nil, nil, nil, nil, excelize.Cell{Value: "Zbir", StyleID: bold}, excelize.Cell{Value: float64(sum) / paraPerRSD, StyleID: moneyBold}}
	if err = sw.SetRow(rowRef(row), total); err != nil {
		return err
	}
	if err = sw.Flush(); err != nil {
		return err
	}
	_, err = f.WriteTo(w)
	return err
}

// businessDay is the order's Belgrade date as a date-only cell value (UTC
// midnight), so Excel shows it without a time or a timezone shift.
func businessDay(t time.Time) time.Time {
	y, m, d := t.In(belgrade).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func rowRef(row int) string { return fmt.Sprintf("A%d", row) }

func ptr[T any](v T) *T { return &v }
