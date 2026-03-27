package app

import (
	"encoding/csv"
	"io"
	"strconv"
)

// WriteCSV writes ElectricUsage records to a CSV writer.
// Each record produces one row with columns: start_time, end_time, watt_hours, cost_cents, meter_name
func WriteCSV(records []ElectricUsage, w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"start_time", "end_time", "watt_hours", "cost_cents", "meter_name"}); err != nil {
		return err
	}
	for _, record := range records {
		costCents := ""
		if record.CostInCents != nil {
			costCents = strconv.FormatInt(*record.CostInCents, 10)
		}
		meterName := ""
		if record.MeterName != nil {
			meterName = *record.MeterName
		}
		row := []string{
			record.StartTime.Format("2006-01-02T15:04:05Z07:00"),
			record.EndTime.Format("2006-01-02T15:04:05Z07:00"),
			strconv.FormatInt(record.WattHours, 10),
			costCents,
			meterName,
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
