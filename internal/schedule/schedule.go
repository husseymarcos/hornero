// Package schedule calculates payment due dates and credit card statement due
// dates. It works with calendar dates only: no time of day, time zone, clock,
// database or network.
package schedule

import "errors"

var (
	ErrInvalidInterval = errors.New("schedule: interval must be between 1 and 24 months")
	ErrInvalidDate     = errors.New("schedule: invalid date")
	ErrInvalidDay      = errors.New("schedule: day must be between 1 and 31")
)

// Common intervals, in months.
const (
	Monthly    = 1
	Bimonthly  = 2
	Quarterly  = 3
	Semiannual = 6
	Annual     = 12
)

// Date is a calendar day without a time of day.
type Date struct {
	Year  int
	Month int
	Day   int
}

// Before reports whether d is earlier than other.
func (d Date) Before(other Date) bool {
	if d.Year != other.Year {
		return d.Year < other.Year
	}
	if d.Month != other.Month {
		return d.Month < other.Month
	}
	return d.Day < other.Day
}

// After reports whether d is later than other.
func (d Date) After(other Date) bool {
	return other.Before(d)
}

// Schedule generates the due dates of one recurring payment. Each date is
// calculated from the anchor, never from the previous date, and clamped to the
// last day of short months.
type Schedule struct {
	anchor      Date
	everyMonths int
	end         Date
	hasEnd      bool
}

// New builds a recurring schedule. everyMonths must be between 1 and 24. A zero
// end date means the schedule never ends; otherwise end is inclusive.
func New(anchor Date, everyMonths int, end Date) (Schedule, error) {
	if everyMonths < 1 || everyMonths > 24 {
		return Schedule{}, ErrInvalidInterval
	}
	if !validDate(anchor) {
		return Schedule{}, ErrInvalidDate
	}

	s := Schedule{anchor: anchor, everyMonths: everyMonths}
	if end != (Date{}) {
		if !validDate(end) {
			return Schedule{}, ErrInvalidDate
		}
		s.end = end
		s.hasEnd = true
	}

	return s, nil
}

// Dates returns the due dates within [from, to], inclusive, in ascending order.
// It returns nil when the range is before the anchor, after the end, or invalid.
func (s Schedule) Dates(from, to Date) []Date {
	if !s.valid() || !validDate(from) || !validDate(to) || from.After(to) {
		return nil
	}
	if s.hasEnd && to.After(s.end) {
		to = s.end
	}
	if from.After(to) || to.Before(s.anchor) {
		return nil
	}

	k := s.firstStep(from)
	var dates []Date
	for {
		d := addMonths(s.anchor, k*s.everyMonths)
		if d.After(to) {
			break
		}
		if !d.Before(from) {
			dates = append(dates, d)
		}
		k++
	}

	return dates
}

// Next returns the first due date on or after from. The boolean is false when
// there is no such date before the schedule ends.
func (s Schedule) Next(from Date) (Date, bool) {
	if !s.valid() || !validDate(from) {
		return Date{}, false
	}

	k := s.firstStep(from)
	for {
		d := addMonths(s.anchor, k*s.everyMonths)
		if !d.Before(from) {
			if s.hasEnd && d.After(s.end) {
				return Date{}, false
			}
			return d, true
		}
		k++
	}
}

// CardDue returns the due date of the credit card statement that includes a
// purchase made on purchase. A purchase on the closing day belongs to that
// statement. The due date is the first occurrence of dueDay strictly after the
// closing date. Both days must be between 1 and 31; day 31 falls on the last day
// of short months.
func CardDue(closeDay, dueDay int, purchase Date) (Date, error) {
	if closeDay < 1 || closeDay > 31 || dueDay < 1 || dueDay > 31 {
		return Date{}, ErrInvalidDay
	}
	if !validDate(purchase) {
		return Date{}, ErrInvalidDate
	}

	year, month := purchase.Year, purchase.Month
	closing := clampedDate(year, month, closeDay)
	if closing.Before(purchase) {
		year, month = nextMonth(year, month)
		closing = clampedDate(year, month, closeDay)
	}

	due := clampedDate(year, month, dueDay)
	if !due.After(closing) {
		year, month = nextMonth(year, month)
		due = clampedDate(year, month, dueDay)
	}

	return due, nil
}

func (s Schedule) valid() bool {
	return s.everyMonths >= 1 && s.everyMonths <= 24 && validDate(s.anchor)
}

// firstStep picks a step at or just before the first occurrence that can reach
// from, avoiding a walk from the anchor when the requested range is far away.
func (s Schedule) firstStep(from Date) int {
	months := monthsBetween(s.anchor, from)
	if months <= 0 {
		return 0
	}

	k := months / s.everyMonths
	if k > 0 {
		k--
	}
	return k
}

func addMonths(anchor Date, months int) Date {
	total := anchor.Year*12 + (anchor.Month - 1) + months
	year := total / 12
	month := total%12 + 1
	return clampedDate(year, month, anchor.Day)
}

func nextMonth(year, month int) (int, int) {
	if month == 12 {
		return year + 1, 1
	}
	return year, month + 1
}

func clampedDate(year, month, day int) Date {
	if last := daysInMonth(year, month); day > last {
		day = last
	}
	return Date{Year: year, Month: month, Day: day}
}

func monthsBetween(from, to Date) int {
	return (to.Year-from.Year)*12 + (to.Month - from.Month)
}

func validDate(d Date) bool {
	if d.Year < 1 || d.Month < 1 || d.Month > 12 || d.Day < 1 {
		return false
	}
	return d.Day <= daysInMonth(d.Year, d.Month)
}

func daysInMonth(year, month int) int {
	switch month {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	default:
		return 31
	}
}
