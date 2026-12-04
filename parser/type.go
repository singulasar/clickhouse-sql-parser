package parser

import "strings"

var intervalUnits = NewSet("MILLISECOND", "SECOND", "MINUTE", "HOUR", "DAY", "WEEK", "MONTH", "QUARTER", "YEAR")

// intervalOperatorUnits are the units INTERVAL expr unit takes besides intervalUnits: plurals, abbreviations and the
// sub-second units.
var intervalOperatorUnits = NewSet(
	"NANOSECOND", "NANOSECONDS", "NS", "MICROSECOND", "MICROSECONDS", "MILLISECONDS", "MS",
	"SECONDS", "SS", "S", "MINUTES", "MI", "N", "HOURS", "HH", "H", "DAYS", "DD", "D", "WEEKS", "WK", "WW",
	"MONTHS", "MM", "M", "QUARTERS", "QQ", "Q", "YEARS", "YYYY", "YY",
	"SQL_TSI_SECOND", "SQL_TSI_MINUTE", "SQL_TSI_HOUR", "SQL_TSI_DAY", "SQL_TSI_WEEK", "SQL_TSI_MONTH",
	"SQL_TSI_QUARTER", "SQL_TSI_YEAR", "SQL_TSI_MILLISECOND", "SQL_TSI_MICROSECOND", "SQL_TSI_NANOSECOND",
)

// isIntervalUnit reports whether name is a unit of INTERVAL expr unit, which has more spellings than the unit of
// EXTRACT(unit FROM expr) and so is not just intervalUnits.
func isIntervalUnit(name string) bool {
	name = strings.ToUpper(name)
	return intervalUnits.Contains(name) || intervalOperatorUnits.Contains(name)
}
