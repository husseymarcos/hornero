package schedule

import (
	"errors"
	"reflect"
	"testing"
)

func date(year, month, day int) Date {
	return Date{Year: year, Month: month, Day: day}
}

func mustSchedule(t *testing.T, anchor Date, everyMonths int, end Date) Schedule {
	t.Helper()

	s, err := New(anchor, everyMonths, end)
	if err != nil {
		t.Fatalf("New(%v, %d, %v): %v", anchor, everyMonths, end, err)
	}
	return s
}

func TestDates(t *testing.T) {
	tests := []struct {
		name   string
		anchor Date
		every  int
		end    Date
		from   Date
		to     Date
		want   []Date
	}{
		{
			name:   "monthly from the 31st in 2027",
			anchor: date(2027, 1, 31),
			every:  Monthly,
			from:   date(2027, 1, 1),
			to:     date(2027, 4, 30),
			want:   []Date{date(2027, 1, 31), date(2027, 2, 28), date(2027, 3, 31), date(2027, 4, 30)},
		},
		{
			name:   "monthly from the 31st in a leap year",
			anchor: date(2028, 1, 31),
			every:  Monthly,
			from:   date(2028, 1, 1),
			to:     date(2028, 3, 31),
			want:   []Date{date(2028, 1, 31), date(2028, 2, 29), date(2028, 3, 31)},
		},
		{
			name:   "annual from leap day",
			anchor: date(2028, 2, 29),
			every:  Annual,
			from:   date(2028, 1, 1),
			to:     date(2032, 2, 29),
			want: []Date{
				date(2028, 2, 29),
				date(2029, 2, 28),
				date(2030, 2, 28),
				date(2031, 2, 28),
				date(2032, 2, 29),
			},
		},
		{
			name:   "bimonthly across the year boundary",
			anchor: date(2026, 11, 15),
			every:  Bimonthly,
			from:   date(2026, 11, 1),
			to:     date(2027, 3, 31),
			want:   []Date{date(2026, 11, 15), date(2027, 1, 15), date(2027, 3, 15)},
		},
		{
			name:   "monthly with inclusive end",
			anchor: date(2027, 1, 10),
			every:  Monthly,
			end:    date(2027, 3, 10),
			from:   date(2027, 1, 1),
			to:     date(2027, 12, 31),
			want:   []Date{date(2027, 1, 10), date(2027, 2, 10), date(2027, 3, 10)},
		},
		{
			name:   "every N months offers quarterly and semiannual",
			anchor: date(2027, 3, 5),
			every:  Quarterly,
			from:   date(2027, 1, 1),
			to:     date(2027, 12, 31),
			want:   []Date{date(2027, 3, 5), date(2027, 6, 5), date(2027, 9, 5), date(2027, 12, 5)},
		},
		{
			name:   "semiannual",
			anchor: date(2027, 2, 28),
			every:  Semiannual,
			from:   date(2027, 1, 1),
			to:     date(2028, 12, 31),
			want:   []Date{date(2027, 2, 28), date(2027, 8, 28), date(2028, 2, 28), date(2028, 8, 28)},
		},
		{
			name:   "every eight months",
			anchor: date(2027, 1, 15),
			every:  8,
			from:   date(2027, 1, 1),
			to:     date(2028, 12, 31),
			want:   []Date{date(2027, 1, 15), date(2027, 9, 15), date(2028, 5, 15)},
		},
		{
			name:   "range before the anchor is empty",
			anchor: date(2027, 5, 10),
			every:  Monthly,
			from:   date(2027, 1, 1),
			to:     date(2027, 5, 9),
			want:   nil,
		},
		{
			name:   "range after the end is empty",
			anchor: date(2027, 1, 10),
			every:  Monthly,
			end:    date(2027, 3, 10),
			from:   date(2027, 3, 11),
			to:     date(2027, 12, 31),
			want:   nil,
		},
		{
			name:   "range includes a single due date at the boundaries",
			anchor: date(2027, 1, 10),
			every:  Monthly,
			from:   date(2027, 2, 10),
			to:     date(2027, 2, 10),
			want:   []Date{date(2027, 2, 10)},
		},
		{
			name:   "inverted range is empty",
			anchor: date(2027, 1, 10),
			every:  Monthly,
			from:   date(2027, 6, 1),
			to:     date(2027, 1, 1),
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := mustSchedule(t, tt.anchor, tt.every, tt.end)
			got := s.Dates(tt.from, tt.to)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Dates(%v, %v) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestDatesAreOrderedAndUnique(t *testing.T) {
	s := mustSchedule(t, date(2027, 1, 31), Monthly, Date{})
	got := s.Dates(date(2027, 1, 1), date(2028, 12, 31))

	for i := range got {
		if !validDate(got[i]) {
			t.Fatalf("invalid date at %d: %v", i, got[i])
		}
		if i > 0 {
			if got[i] == got[i-1] {
				t.Fatalf("duplicate date at %d: %v", i, got[i])
			}
			if got[i].Before(got[i-1]) {
				t.Fatalf("dates out of order at %d: %v after %v", i, got[i], got[i-1])
			}
		}
	}
}

func TestDatesRangeUnion(t *testing.T) {
	s := mustSchedule(t, date(2027, 1, 31), Monthly, Date{})

	whole := s.Dates(date(2027, 1, 1), date(2027, 6, 30))
	first := s.Dates(date(2027, 1, 1), date(2027, 3, 31))
	second := s.Dates(date(2027, 4, 1), date(2027, 6, 30))
	union := append(first, second...)

	if !reflect.DeepEqual(whole, union) {
		t.Fatalf("January to June = %v, want union %v", whole, union)
	}
}

func TestNext(t *testing.T) {
	s := mustSchedule(t, date(2027, 1, 31), Monthly, date(2027, 4, 30))

	tests := []struct {
		name   string
		from   Date
		want   Date
		wantOK bool
	}{
		{name: "before the anchor", from: date(2026, 12, 1), want: date(2027, 1, 31), wantOK: true},
		{name: "on a due date", from: date(2027, 1, 31), want: date(2027, 1, 31), wantOK: true},
		{name: "after a due date", from: date(2027, 2, 1), want: date(2027, 2, 28), wantOK: true},
		{name: "on the clamped date", from: date(2027, 2, 28), want: date(2027, 2, 28), wantOK: true},
		{name: "on the inclusive end", from: date(2027, 4, 30), want: date(2027, 4, 30), wantOK: true},
		{name: "after the end", from: date(2027, 5, 1), wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := s.Next(tt.from)
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("Next(%v) = (%v, %v), want (%v, %v)", tt.from, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestCardDue(t *testing.T) {
	tests := []struct {
		name     string
		closeDay int
		dueDay   int
		purchase Date
		want     Date
	}{
		{
			name:     "purchase on closing day belongs to that statement",
			closeDay: 25,
			dueDay:   5,
			purchase: date(2027, 1, 25),
			want:     date(2027, 2, 5),
		},
		{
			name:     "purchase after closing day goes to the next statement",
			closeDay: 25,
			dueDay:   5,
			purchase: date(2027, 1, 26),
			want:     date(2027, 3, 5),
		},
		{
			name:     "due day later than closing day in the same month",
			closeDay: 10,
			dueDay:   20,
			purchase: date(2027, 3, 10),
			want:     date(2027, 3, 20),
		},
		{
			name:     "due day equal to closing day moves to next month",
			closeDay: 10,
			dueDay:   10,
			purchase: date(2027, 3, 10),
			want:     date(2027, 4, 10),
		},
		{
			name:     "closing day 31 clamps to the end of February",
			closeDay: 31,
			dueDay:   5,
			purchase: date(2027, 2, 28),
			want:     date(2027, 3, 5),
		},
		{
			name:     "closing day 31 in a leap February",
			closeDay: 31,
			dueDay:   1,
			purchase: date(2028, 2, 29),
			want:     date(2028, 3, 1),
		},
		{
			name:     "due day 31 clamps to the end of a short month",
			closeDay: 25,
			dueDay:   31,
			purchase: date(2027, 4, 2),
			want:     date(2027, 4, 30),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CardDue(tt.closeDay, tt.dueDay, tt.purchase)
			if err != nil {
				t.Fatalf("CardDue(%d, %d, %v): %v", tt.closeDay, tt.dueDay, tt.purchase, err)
			}
			if got != tt.want {
				t.Fatalf("CardDue(%d, %d, %v) = %v, want %v", tt.closeDay, tt.dueDay, tt.purchase, got, tt.want)
			}
		})
	}
}

func TestValidation(t *testing.T) {
	if _, err := New(date(2027, 1, 10), 0, Date{}); !errors.Is(err, ErrInvalidInterval) {
		t.Fatalf("interval 0: err = %v, want ErrInvalidInterval", err)
	}
	if _, err := New(date(2027, 1, 10), 25, Date{}); !errors.Is(err, ErrInvalidInterval) {
		t.Fatalf("interval 25: err = %v, want ErrInvalidInterval", err)
	}
	if _, err := New(date(2027, 2, 29), Monthly, Date{}); !errors.Is(err, ErrInvalidDate) {
		t.Fatalf("invalid anchor: err = %v, want ErrInvalidDate", err)
	}
	if _, err := New(date(2027, 1, 10), Monthly, date(2027, 2, 30)); !errors.Is(err, ErrInvalidDate) {
		t.Fatalf("invalid end: err = %v, want ErrInvalidDate", err)
	}
	if _, err := CardDue(0, 5, date(2027, 1, 10)); !errors.Is(err, ErrInvalidDay) {
		t.Fatalf("close day 0: err = %v, want ErrInvalidDay", err)
	}
	if _, err := CardDue(25, 32, date(2027, 1, 10)); !errors.Is(err, ErrInvalidDay) {
		t.Fatalf("due day 32: err = %v, want ErrInvalidDay", err)
	}
	if _, err := CardDue(25, 5, date(2027, 2, 29)); !errors.Is(err, ErrInvalidDate) {
		t.Fatalf("invalid purchase: err = %v, want ErrInvalidDate", err)
	}
}
